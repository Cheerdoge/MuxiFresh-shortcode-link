package main

type Code struct {
	Code      string
	Url       string
	Frequency int
}

var codeMap = make(map[string]Code)

func AddCode(code string, url string) string {
	newCode := Code{
		Code: code,
		Url:  url,
	}
	_, ok := codeMap[code]
	if ok {
		return "短码已存在"
	}
	codeMap[code] = newCode
	return "短码添加成功"
}

func GetCode(code string) (Code, bool) {
	c, ok := codeMap[code]
	return c, ok
}

func DeleteCode(code string) {
	delete(codeMap, code)
}

func UpdateKey(oldcode, newcode string) {
	c, ok := GetCode(oldcode)
	if ok {
		c.Code = newcode
		codeMap[newcode] = c
		delete(codeMap, oldcode)
	}
}

func UpdateFrequency(code string) {
	c, ok := GetCode(code)
	if ok {
		c.Frequency++
		codeMap[code] = c
	}
}

func GetAllCodes() []Code {
	codes := make([]Code, 0, len(codeMap))
	for _, c := range codeMap {
		codes = append(codes, c)
	}
	return codes
}

func FindUrlByCode(code string) (Code, bool) {
	c, ok := GetCode(code)
	if ok {
		return c, true
	}
	return Code{}, false
}
