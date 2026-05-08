package validate

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	invoicemodel "github.com/beatinaniwa/mf-cli/internal/model/invoice"
)

// invoiceDateLayouts lists the date formats accepted by the Invoice
// API for billing_date / due_date / sales_date fields.
//
// The OpenAPI spec declares `format: date` and uses examples like
// "2023/08/24" (slash-separated). To stay forgiving we also accept the
// canonical ISO form "2006-01-02"; both are normalized server-side.
var invoiceDateLayouts = []string{
	"2006-01-02",
	"2006/01/02",
}

// ValidateInvoiceDate checks that s is a valid invoice-style date.
func ValidateInvoiceDate(s string) error {
	for _, layout := range invoiceDateLayouts {
		if _, err := time.Parse(layout, s); err == nil {
			return nil
		}
	}
	return fmt.Errorf("invalid date %q: expected YYYY-MM-DD or YYYY/MM/DD", s)
}

// invoiceItemExciseValues mirrors the enum on
// `components.schemas.BillingItem.excise` (and CreateBillingItem).
var invoiceItemExciseValues = []string{
	"untaxable",
	"non_taxable",
	"tax_exemption",
	"five_percent",
	"eight_percent",
	"eight_percent_as_reduced_tax_rate",
	"ten_percent",
}

// invoice spec field length limits derived from
// `components.requestBodies.BillingNewTemplateCreateRequest`.
const (
	invoiceTitleMaxLen            = 200
	invoiceMemoMaxLen             = 450
	invoicePaymentConditionMaxLen = 250
	invoiceBillingNumberMaxLen    = 30
	invoiceNoteMaxLen             = 2000
	invoiceDocumentNameMaxLen     = 25
	invoiceTagMaxLen              = 255
	invoiceItemNameMaxLen         = 450
	invoiceItemDetailMaxLen       = 200
	invoiceItemUnitMaxLen         = 20
	invoiceItemDeliveryNumberMax  = 30
)

// ValidateInvoiceCreateRequest applies client-side checks before
// posting an invoice draft. Mirrors the spec's `required` and
// `maxLength` / enum constraints; keeps the API call as the source of
// truth for everything else (e.g. department membership).
func ValidateInvoiceCreateRequest(req *invoicemodel.CreateBillingRequest) error {
	if req == nil {
		return fmt.Errorf("create request is nil")
	}
	if strings.TrimSpace(req.DepartmentID) == "" {
		return fmt.Errorf("department_id is required")
	}
	if strings.TrimSpace(req.BillingDate) == "" {
		return fmt.Errorf("billing_date is required")
	}
	if err := ValidateInvoiceDate(req.BillingDate); err != nil {
		return fmt.Errorf("billing_date: %w", err)
	}
	if req.DueDate != nil && *req.DueDate != "" {
		if err := ValidateInvoiceDate(*req.DueDate); err != nil {
			return fmt.Errorf("due_date: %w", err)
		}
	}
	if req.SalesDate != nil && *req.SalesDate != "" {
		if err := ValidateInvoiceDate(*req.SalesDate); err != nil {
			return fmt.Errorf("sales_date: %w", err)
		}
	}
	if err := validateOptionalMaxLen("title", req.Title, invoiceTitleMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("memo", req.Memo, invoiceMemoMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("payment_condition", req.PaymentCondition, invoicePaymentConditionMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("billing_number", req.BillingNumber, invoiceBillingNumberMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("note", req.Note, invoiceNoteMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("document_name", req.DocumentName, invoiceDocumentNameMaxLen); err != nil {
		return err
	}
	if err := validateTagNames(req.TagNames); err != nil {
		return err
	}
	for i, item := range req.Items {
		if err := validateInvoiceCreateItem(i, item); err != nil {
			return err
		}
	}
	return nil
}

// ValidateInvoiceUpdateRequest validates the optional fields on an
// update payload. No top-level field is required; we only check format
// when a value is supplied.
func ValidateInvoiceUpdateRequest(req *invoicemodel.UpdateBillingRequest) error {
	if req == nil {
		return fmt.Errorf("update request is nil")
	}
	if req.BillingDate != nil && *req.BillingDate != "" {
		if err := ValidateInvoiceDate(*req.BillingDate); err != nil {
			return fmt.Errorf("billing_date: %w", err)
		}
	}
	if req.DueDate != nil && *req.DueDate != "" {
		if err := ValidateInvoiceDate(*req.DueDate); err != nil {
			return fmt.Errorf("due_date: %w", err)
		}
	}
	if req.SalesDate != nil && *req.SalesDate != "" {
		if err := ValidateInvoiceDate(*req.SalesDate); err != nil {
			return fmt.Errorf("sales_date: %w", err)
		}
	}
	if err := validateOptionalMaxLen("title", req.Title, invoiceTitleMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("memo", req.Memo, invoiceMemoMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("payment_condition", req.PaymentCondition, invoicePaymentConditionMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("billing_number", req.BillingNumber, invoiceBillingNumberMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("note", req.Note, invoiceNoteMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen("document_name", req.DocumentName, invoiceDocumentNameMaxLen); err != nil {
		return err
	}
	if err := validateTagNames(req.TagNames); err != nil {
		return err
	}
	return nil
}

func validateInvoiceCreateItem(idx int, item invoicemodel.CreateBillingItem) error {
	// Per spec: when item_id is omitted, excise is required.
	if (item.ItemID == nil || *item.ItemID == "") && (item.Excise == nil || *item.Excise == "") {
		return fmt.Errorf("items[%d]: excise is required when item_id is not set", idx)
	}
	if item.Excise != nil && *item.Excise != "" {
		if err := ValidateEnum(*item.Excise, invoiceItemExciseValues); err != nil {
			return fmt.Errorf("items[%d].excise: %w", idx, err)
		}
	}
	if err := validateOptionalMaxLen(fmt.Sprintf("items[%d].name", idx), item.Name, invoiceItemNameMaxLen); err != nil {
		return err
	}
	if item.Name != nil && len(strings.TrimSpace(*item.Name)) == 0 && item.ItemID == nil {
		return fmt.Errorf("items[%d].name must not be blank", idx)
	}
	if err := validateOptionalMaxLen(fmt.Sprintf("items[%d].detail", idx), item.Detail, invoiceItemDetailMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen(fmt.Sprintf("items[%d].unit", idx), item.Unit, invoiceItemUnitMaxLen); err != nil {
		return err
	}
	if err := validateOptionalMaxLen(fmt.Sprintf("items[%d].delivery_number", idx), item.DeliveryNumber, invoiceItemDeliveryNumberMax); err != nil {
		return err
	}
	if item.Price != nil {
		if err := validateInvoiceNumber(fmt.Sprintf("items[%d].price", idx), *item.Price); err != nil {
			return err
		}
	}
	if item.Quantity != nil {
		if err := validateInvoiceNumber(fmt.Sprintf("items[%d].quantity", idx), *item.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func validateTagNames(tags *[]string) error {
	if tags == nil {
		return nil
	}
	for i, tag := range *tags {
		if utf8.RuneCountInString(tag) > invoiceTagMaxLen {
			return fmt.Errorf("tag_names[%d] exceeds %d characters", i, invoiceTagMaxLen)
		}
	}
	return nil
}

// validateOptionalMaxLen enforces an OpenAPI `maxLength` constraint,
// which is specified in characters (code points) — not bytes. Using
// len() would falsely reject otherwise-valid Japanese inputs because
// each character is 3 bytes in UTF-8.
func validateOptionalMaxLen(name string, ptr *string, max int) error {
	if ptr == nil {
		return nil
	}
	if utf8.RuneCountInString(*ptr) > max {
		return fmt.Errorf("%s exceeds %d characters", name, max)
	}
	return nil
}

func validateInvoiceNumber(name string, n json.Number) error {
	s := string(n)
	if s == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	// Use json.Number's float parser to detect malformed values without
	// committing to a particular numeric type.
	if _, err := n.Float64(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}
