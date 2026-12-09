// Package validation runs the same offline receipt validator shipped in the Java SDK.
package validation

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/cheqi-io/cheqi-sdk-go/models"
	"github.com/tetratelabs/wazero"
)

//go:embed cheqi-receipt-validator.wasm
var wasm []byte

//go:embed manifest.json
var manifest []byte

const maxInput = 2 << 20

type engine struct {
	runtime wazero.Runtime
	module  wazero.CompiledModule
}

var load = sync.OnceValues(func() (*engine, error) {
	var metadata struct {
		ABIVersion  int
		SourceDirty *bool
		SHA256      string
	}
	if err := json.Unmarshal(manifest, &metadata); err != nil {
		return nil, err
	}
	if metadata.ABIVersion != 1 || metadata.SourceDirty == nil || *metadata.SourceDirty || fmt.Sprintf("%x", sha256.Sum256(wasm)) != metadata.SHA256 {
		return nil, errors.New("invalid receipt validator bundle")
	}
	ctx := context.Background()
	r := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(1024).WithCloseOnContextDone(true))
	m, err := r.CompileModule(ctx, wasm)
	if err != nil {
		r.Close(ctx)
		return nil, err
	}
	return &engine{r, m}, nil
})

// ValidateJSON returns a report even for malformed or oversized input.
func ValidateJSON(ctx context.Context, data []byte) (*models.InvoiceValidationReport, error) {
	if data == nil {
		return nil, models.NewSDKError("receipt payload is required", models.ErrorCodeValidation, 0, nil)
	}
	e, err := load()
	if err == nil {
		var report *models.InvoiceValidationReport
		report, err = e.validate(ctx, data)
		if err == nil {
			return report, nil
		}
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, models.NewSDKError("receipt payload validator is unavailable", "CONFIGURATION_ERROR", 0, err)
}

func (e *engine) validate(ctx context.Context, data []byte) (*models.InvoiceValidationReport, error) {
	instance, err := e.runtime.InstantiateModule(ctx, e.module, wazero.NewModuleConfig().WithName(""))
	if err != nil {
		return nil, err
	}
	defer instance.Close(ctx)
	call := func(name string, args ...uint64) (uint32, error) {
		fn := instance.ExportedFunction("cheqi_validator_" + name)
		if fn == nil {
			return 0, fmt.Errorf("missing validator export %s", name)
		}
		result, err := fn.Call(ctx, args...)
		if err != nil || len(result) == 0 {
			return 0, err
		}
		return uint32(result[0]), nil
	}
	pages, bounded := instance.Memory().Definition().Max()
	if !bounded || pages != 1024 {
		return nil, errors.New("unsupported validator memory limits")
	}
	version, err := call("abi_version")
	if err != nil {
		return nil, err
	}
	if version != 1 {
		return nil, errors.New("unsupported validator ABI")
	}
	ptr, err := call("alloc", uint64(min(len(data), maxInput+1)))
	if err != nil {
		return nil, err
	}
	if ptr != 0 {
		if len(data) > maxInput || !instance.Memory().Write(ptr, data) {
			return nil, errors.New("invalid validator input buffer")
		}
		if _, err = call("validate"); err != nil {
			return nil, err
		}
	}
	result, err := call("result_ptr")
	if err != nil {
		return nil, err
	}
	length, err := call("result_len")
	if err != nil {
		return nil, err
	}
	b, ok := instance.Memory().Read(result, length)
	if !ok {
		return nil, errors.New("invalid validator report buffer")
	}
	var report models.InvoiceValidationReport
	if err = json.Unmarshal(b, &report); err != nil {
		return nil, err
	}
	if report.Profile != "EN16931_CORE_2017_V1" || report.CompleteDocument || report.Issues == nil || report.Valid != (len(report.Issues) == 0) {
		return nil, errors.New("invalid validator report")
	}
	return &report, nil
}

func Validate(ctx context.Context, payload *models.ReceiptPayload) (*models.InvoiceValidationReport, error) {
	_, report, err := check(ctx, payload)
	return report, err
}

// RequireValidJSON returns the exact bytes that passed validation for encryption.
func RequireValidJSON(ctx context.Context, payload *models.ReceiptPayload) ([]byte, error) {
	data, report, err := check(ctx, payload)
	if err != nil {
		return nil, err
	}
	if !report.Valid {
		messages := make([]string, len(report.Issues))
		for i, issue := range report.Issues {
			messages[i] = issue.RuleID + " at " + issue.Path + ": " + issue.Message
		}
		return nil, &models.SDKError{Message: "invalid receipt payload: " + strings.Join(messages, ", "), ErrorCode: models.ErrorCodeValidation, ValidationReport: report}
	}
	return data, nil
}

func check(ctx context.Context, payload *models.ReceiptPayload) ([]byte, *models.InvoiceValidationReport, error) {
	if payload == nil {
		return nil, nil, models.NewSDKError("receipt payload is required", models.ErrorCodeValidation, 0, nil)
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, nil, models.NewSDKError("receipt payload cannot be serialized", models.ErrorCodeValidation, 0, err)
	}
	// Java's validation wire format quotes BigDecimal fields. Keep their exact scale
	// while leaving quantities, percentages and tax rates as JSON numbers.
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		return nil, nil, err
	}
	applyPayloadFormat(object, reflect.TypeOf(*payload))
	data, err = json.Marshal(object)
	if err != nil {
		return nil, nil, err
	}
	report, err := ValidateJSON(ctx, data)
	return data, report, err
}

// Follow the generated JSON tags so optional empty collections and text are
// omitted just as in Java. Required empty collections are significant.
func applyPayloadFormat(value any, typ reflect.Type) {
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch v := value.(type) {
	case map[string]any:
		if typ.Kind() != reflect.Struct {
			return
		}
		for _, field := range reflect.VisibleFields(typ) {
			name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
			child, ok := v[name]
			if !ok {
				continue
			}
			ft := field.Type
			for ft.Kind() == reflect.Pointer {
				ft = ft.Elem()
			}
			if options == "omitempty" {
				switch x := child.(type) {
				case string:
					if x == "" {
						delete(v, name)
						continue
					}
				case []any:
					if len(x) == 0 {
						delete(v, name)
						continue
					}
				}
			}
			if ft == reflect.TypeOf(models.Decimal("")) {
				if n, ok := child.(json.Number); ok {
					v[name] = n.String()
				}
			} else {
				applyPayloadFormat(child, ft)
			}
		}
	case []any:
		for _, child := range v {
			applyPayloadFormat(child, typ.Elem())
		}
	}
}
