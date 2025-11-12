package global

func errcodeInit() {
	ErrorCodeMap = map[int]map[string]string{
		9000: {
			"zh_CN": "内部错误",
			"en_US": "internal error",
			"zh_TW": "內部錯誤",
			"ja_JA": "内部エラー",
			"ko_KO": "내부 오류",
			"th_TH": "ข้อผิดพลาดภายใน",
		},
		9001: {
			"zh_CN": "请求参数非法",
			"en_US": "The request parameter is illegal",
			"zh_TW": "請求參數非法",
			"ja_JA": "リクエストパラメータが不正です",
			"ko_KO": "요청 매개변수가 잘못되었습니다",
			"th_TH": "พารามิเตอร์คำขอไม่ถูกต้อง",
		},
		10003: {
			"zh_CN": "姓名不能重复",
			"en_US": "The name must not be repeated",
			"zh_TW": "姓名不能重複",
			"ja_JA": "名前を繰り返すことはできません",
			"ko_KO": "이름은 반복할 수 없습니다.",
			"th_TH": "ชื่อไม่สามารถทำซ้ำได้",
		},
		10004: {
			"zh_CN": "审核中，请勿重复提交",
			"en_US": "under review, please do not repeat submission",
			"zh_TW": "審核中，請勿重複提交",
			"ja_JA": "審査中のため、再送信しないでください",
			"ko_KO": "검토중이므로 다시 제출하지 마세요.",
			"th_TH": "อยู่ระหว่างการตรวจสอบ โปรดอย่าส่งอีกครั้ง",
		},
		10005: {
			"zh_CN": "签名验证失败",
			"en_US": "signature verification failed",
			"zh_TW": "簽名驗證失敗",
			"ja_JA": "署名の検証に失敗しました",
			"ko_KO": "서명 검증 실패",
			"th_TH": "การตรวจสอบลายเซ็นล้มเหลว้",
		},
	}
}

func GetErrMsg(code int, lang, msg string) string {
	emsg := ErrorCodeMap[code][lang]
	if emsg == "" {
		emsg = msg
	}

	return emsg
}
