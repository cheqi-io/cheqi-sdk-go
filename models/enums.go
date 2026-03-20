package models

// PaymentType represents the type of payment.
type PaymentType string

const (
	PaymentTypeCard        PaymentType = "CARD_PAYMENT"
	PaymentTypeDirectDebit PaymentType = "DIRECT_DEBIT"
	PaymentTypeCash        PaymentType = "CASH"
)

// CardProvider represents a card provider.
type CardProvider string

const (
	CardProviderVisa            CardProvider = "VISA"
	CardProviderMastercard      CardProvider = "MASTERCARD"
	CardProviderMaestro         CardProvider = "MAESTRO"
	CardProviderAmericanExpress CardProvider = "AMERICAN_EXPRESS"
)

// ReceiptFormat represents a receipt format.
type ReceiptFormat string

const (
	ReceiptFormatCheqi  ReceiptFormat = "CHEQI"
	ReceiptFormatUBLXML ReceiptFormat = "UBL_XML"
)

// ReceiverType represents a receiver type.
type ReceiverType string

const (
	ReceiverTypeWebhook           ReceiverType = "WEBHOOK"
	ReceiverTypeDevice            ReceiverType = "DEVICE"
	ReceiverTypeClientApplication ReceiverType = "CLIENT_APPLICATION"
	ReceiverTypeCompany           ReceiverType = "COMPANY"
)

// RecipientEntityType represents a recipient entity type.
type RecipientEntityType string

const (
	RecipientEntityTypeBusiness RecipientEntityType = "BUSINESS"
	RecipientEntityTypeConsumer RecipientEntityType = "CONSUMER"
)

// DeliveryStatus represents the outcome of receipt delivery.
type DeliveryStatus string

const (
	DeliveryStatusDeliveredDigital DeliveryStatus = "DELIVERED_DIGITAL"
	DeliveryStatusDeliveredEmail   DeliveryStatus = "DELIVERED_EMAIL"
	DeliveryStatusCustomerNotFound DeliveryStatus = "CUSTOMER_NOT_FOUND"
	DeliveryStatusFailed           DeliveryStatus = "FAILED"
)

// BarcodeType represents a barcode type.
type BarcodeType string

const (
	BarcodeTypeQRCode     BarcodeType = "QR_CODE"
	BarcodeTypeEAN13      BarcodeType = "EAN_13"
	BarcodeTypeEAN8       BarcodeType = "EAN_8"
	BarcodeTypeCODE128    BarcodeType = "CODE_128"
	BarcodeTypeUPCA       BarcodeType = "UPC_A"
	BarcodeTypeDataMatrix BarcodeType = "DATA_MATRIX"
)

// KeyAlgorithm represents a key algorithm.
type KeyAlgorithm string

const (
	KeyAlgorithmRSA KeyAlgorithm = "RSA"
)

// VatRegime represents a VAT regime.
type VatRegime string

const (
	VatRegimeDomestic     VatRegime = "DOMESTIC"
	VatRegimeIntraEU      VatRegime = "INTRA_EU"
	VatRegimeExport       VatRegime = "EXPORT"
	VatRegimeReverseCharge VatRegime = "REVERSE_CHARGE"
)

// UnitCode represents UN/ECE Recommendation 20 unit codes.
type UnitCode string

const (
	UnitCodeOne      UnitCode = "C62"
	UnitCodeKilogram UnitCode = "KGM"
	UnitCodeGram     UnitCode = "GRM"
	UnitCodeLiter    UnitCode = "LTR"
	UnitCodeMilliliter UnitCode = "MLT"
	UnitCodeMeter    UnitCode = "MTR"
	UnitCodeCentimeter UnitCode = "CMT"
	UnitCodeMillimeter UnitCode = "MMT"
	UnitCodePiece    UnitCode = "H87"
	UnitCodePack     UnitCode = "PK"
	UnitCodeBox      UnitCode = "BX"
	UnitCodeHour     UnitCode = "HUR"
	UnitCodeMinute   UnitCode = "MIN"
	UnitCodeDay      UnitCode = "DAY"
	UnitCodeWeek     UnitCode = "WEE"
	UnitCodeMonth    UnitCode = "MON"
	UnitCodeYear     UnitCode = "ANN"
	UnitCodeSquareMeter UnitCode = "MTK"
)
