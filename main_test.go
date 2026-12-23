package main

import (
	"testing"
)

func TestFormat(t *testing.T) {
	cases := [][]string{
		{"testCase", "test-case"},
		{"TestCase", "test-case"},
		{"Test Case", "test-case"},
		{" Test Case", "test-case"},
		{"Test Case ", "test-case"},
		{" Test Case ", "test-case"},
		{"test", "test"},
		{"test-case", "test-case"},
		{"Test", "test"},
		{"", ""},
		{"ManyManyWords", "many-many-words"},
		{"manyManyWords", "many-many-words"},
		{"AnyKind of-string", "any-kind-of-string"},
		{"numbers2and55with000", "numbers2and55with000"},
		{"JSONData", "jsondata"},
		{"userID", "user-id"},
		{"AAAbbb", "aaabbb"},
		{"(test) case", "test-case"},
		{"__init__", "init"},
		{"!!!", ""},
		{"_private name_", "private-name"},
		{"Été", "ete"},
		{"Ünïcode Straße", "unicode-strasse"},
		{"Ångström Çà", "angstrom-ca"},
		{"cafe\u0301 NFD", "cafe-nfd"},
		{"Smørrebrød Łódź", "smorrebrod-lodz"},
		{"Æther Œuvre", "aether-oeuvre"},
		{"Þór Đà Nẵng", "thor-da-nang"},
		{"déjàVu", "deja-vu"},
		{"Привет Мир", "привет-мир"},
		{"Трои\u0306ка", "тро\u0439ка"},
		{"ไม้ ไทย", "ไม้-ไทย"},
		{"日本 語", "日本-語"},
	}
	for _, i := range cases {
		in := i[0]
		out := i[1]
		result := Format(in)
		if result != out {
			t.Errorf("'%s' ('%s' != '%s')", in, result, out)
		}
	}
}
