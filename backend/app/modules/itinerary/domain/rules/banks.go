package rules

// Bank is a Vietnamese bank in the NAPAS 247 network, identified in VietQR by its BIN.
type Bank struct {
	BIN       string `json:"bin"`
	ShortName string `json:"short_name"`
	Name      string `json:"name"`
}

// Banks lists the banks a member can pick when typing an account by hand (E7-S6). A QR read from an image may name
// any BIN; unknown ones are still accepted and shown by number. BINs follow the NAPAS list published by VietQR.
var Banks = []Bank{
	{"970436", "Vietcombank", "Ngân hàng TMCP Ngoại thương Việt Nam"},
	{"970415", "VietinBank", "Ngân hàng TMCP Công thương Việt Nam"},
	{"970418", "BIDV", "Ngân hàng TMCP Đầu tư và Phát triển Việt Nam"},
	{"970405", "Agribank", "Ngân hàng Nông nghiệp và Phát triển Nông thôn Việt Nam"},
	{"970407", "Techcombank", "Ngân hàng TMCP Kỹ thương Việt Nam"},
	{"970422", "MB Bank", "Ngân hàng TMCP Quân đội"},
	{"970416", "ACB", "Ngân hàng TMCP Á Châu"},
	{"970432", "VPBank", "Ngân hàng TMCP Việt Nam Thịnh Vượng"},
	{"970423", "TPBank", "Ngân hàng TMCP Tiên Phong"},
	{"970403", "Sacombank", "Ngân hàng TMCP Sài Gòn Thương Tín"},
	{"970437", "HDBank", "Ngân hàng TMCP Phát triển TP. Hồ Chí Minh"},
	{"970441", "VIB", "Ngân hàng TMCP Quốc tế Việt Nam"},
	{"970443", "SHB", "Ngân hàng TMCP Sài Gòn – Hà Nội"},
	{"970431", "Eximbank", "Ngân hàng TMCP Xuất Nhập khẩu Việt Nam"},
	{"970426", "MSB", "Ngân hàng TMCP Hàng Hải Việt Nam"},
	{"970448", "OCB", "Ngân hàng TMCP Phương Đông"},
	{"970440", "SeABank", "Ngân hàng TMCP Đông Nam Á"},
	{"970449", "LPBank", "Ngân hàng TMCP Lộc Phát Việt Nam"},
	{"970428", "Nam A Bank", "Ngân hàng TMCP Nam Á"},
	{"970409", "Bac A Bank", "Ngân hàng TMCP Bắc Á"},
	{"970425", "ABBANK", "Ngân hàng TMCP An Bình"},
	{"970427", "VietABank", "Ngân hàng TMCP Việt Á"},
	{"970419", "NCB", "Ngân hàng TMCP Quốc Dân"},
	{"970412", "PVcomBank", "Ngân hàng TMCP Đại Chúng Việt Nam"},
	{"970452", "KienlongBank", "Ngân hàng TMCP Kiên Long"},
	{"970400", "Saigonbank", "Ngân hàng TMCP Sài Gòn Công Thương"},
	{"970429", "SCB", "Ngân hàng TMCP Sài Gòn"},
	{"970433", "VietBank", "Ngân hàng TMCP Việt Nam Thương Tín"},
	{"970438", "BaoViet Bank", "Ngân hàng TMCP Bảo Việt"},
	{"970430", "PGBank", "Ngân hàng TMCP Thịnh vượng và Phát triển"},
	{"970454", "BVBank", "Ngân hàng TMCP Bản Việt"},
	{"970406", "DongA Bank", "Ngân hàng TMCP Đông Á"},
	{"970408", "GPBank", "Ngân hàng TM TNHH MTV Dầu Khí Toàn Cầu"},
	{"970444", "CBBank", "Ngân hàng TM TNHH MTV Xây dựng Việt Nam"},
	{"546034", "CAKE", "CAKE by VPBank"},
	{"546035", "Ubank", "Ubank by VPBank"},
	{"963388", "Timo", "Timo by Bản Việt"},
	{"970424", "Shinhan Bank", "Ngân hàng TNHH MTV Shinhan Việt Nam"},
	{"970457", "Woori Bank", "Ngân hàng TNHH MTV Woori Việt Nam"},
	{"970458", "UOB", "Ngân hàng TNHH MTV United Overseas Bank Việt Nam"},
	{"970410", "Standard Chartered", "Ngân hàng TNHH MTV Standard Chartered Việt Nam"},
	{"458761", "HSBC", "Ngân hàng TNHH MTV HSBC Việt Nam"},
	{"422589", "CIMB", "Ngân hàng TNHH MTV CIMB Việt Nam"},
	{"970434", "Indovina Bank", "Ngân hàng TNHH Indovina"},
	{"970421", "VRB", "Ngân hàng Liên doanh Việt – Nga"},
	{"970442", "Hong Leong Bank", "Ngân hàng TNHH MTV Hong Leong Việt Nam"},
	{"970439", "Public Bank", "Ngân hàng TNHH MTV Public Việt Nam"},
}

// BankByBIN finds a listed bank.
func BankByBIN(bin string) (Bank, bool) {
	for _, b := range Banks {
		if b.BIN == bin {
			return b, true
		}
	}
	return Bank{}, false
}

// BankLabel names a bank for display: its short name, or the BIN when it is not listed.
func BankLabel(bin string) string {
	if b, ok := BankByBIN(bin); ok {
		return b.ShortName
	}
	return "BIN " + bin
}
