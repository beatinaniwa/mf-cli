package model

type PostVouchersRequest struct {
	JournalID    *string       `json:"journal_id"`
	VoucherFiles []VoucherFile `json:"voucher_files"`
}

type VoucherFile struct {
	FileName string `json:"file_name"`
	FileData string `json:"file_data"`
}

type PostVouchersResponse struct {
	VoucherFileIDs []VoucherFileID `json:"voucher_file_ids"`
}

type VoucherFileID struct {
	FileName string `json:"file_name"`
	FileID   string `json:"file_id"`
}

type DeleteVouchersRequest struct {
	JournalID     string `json:"journal_id"`
	VoucherFileID string `json:"voucher_file_id"`
}
