package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

type Simple struct {
	ID       int
	Username string
	Active   bool
}

type IDBlock struct {
	ID int
}

func TestSimple(t *testing.T) {
	expected := &Simple{
		ID:       42,
		Username: "rvasily",
		Active:   true,
	}
	jsonRaw, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}

	var tmpData any
	err = json.Unmarshal(jsonRaw, &tmpData)
	if err != nil {
		t.Fatal(err)
	}

	result := new(Simple)
	err = i2s(tmpData, result)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("results not match\nGot:\n%#v\nExpected:\n%#v", result, expected)
	}
}

type Complex struct {
	SubSimple  Simple
	ManySimple []Simple
	Blocks     []IDBlock
}

func TestComplex(t *testing.T) {
	smpl := Simple{
		ID:       42,
		Username: "rvasily",
		Active:   true,
	}
	expected := &Complex{
		SubSimple:  smpl,
		ManySimple: []Simple{smpl, smpl},
		Blocks:     []IDBlock{{ID: 42}, {ID: 42}},
	}

	jsonRaw, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}

	var tmpData any
	err = json.Unmarshal(jsonRaw, &tmpData)
	if err != nil {
		t.Fatal(err)
	}

	result := new(Complex)
	err = i2s(tmpData, result)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("results not match\nGot:\n%#v\nExpected:\n%#v", result, expected)
	}
}

func TestSlice(t *testing.T) {
	smpl := Simple{
		ID:       42,
		Username: "rvasily",
		Active:   true,
	}
	expected := []Simple{smpl, smpl}

	jsonRaw, err := json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}

	var tmpData any
	err = json.Unmarshal(jsonRaw, &tmpData)
	if err != nil {
		t.Fatal(err)
	}

	result := []Simple{}
	err = i2s(tmpData, &result)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(expected, result) {
		t.Errorf("results not match\nGot:\n%#v\nExpected:\n%#v", result, expected)
	}
}

type ErrorCase struct {
	Result   any
	JSONData string
}

// Аккуратно в этом тесте
// Писать надо именно в то что пришло
func TestErrors(t *testing.T) {
	cases := []ErrorCase{
		// "Active":"DA" - string вместо bool
		{
			&Simple{},
			`{"ID":42,"Username":"rvasily","Active":"DA"}`,
		},
		// "ID":"42" - string вместо int
		{
			&Simple{},
			`{"ID":"42","Username":"rvasily","Active":true}`,
		},
		// "Username":100500 - int вместо string
		{
			&Simple{},
			`{"ID":42,"Username":100500,"Active":true}`,
		},
		// "ManySimple":{} - ждём слайс, получаем структуру
		{
			&Complex{},
			`{"SubSimple":{"ID":42,"Username":"rvasily","Active":true},"ManySimple":{}}`,
		},
		// "SubSimple":true - ждём структуру, получаем bool
		{
			&Complex{},
			`{"SubSimple":true,"ManySimple":[{"ID":42,"Username":"rvasily","Active":true}]}`,
		},
		// Ожидаем структуру - пришел массив
		{
			&Simple{},
			`[{"ID":42,"Username":"rvasily","Active":true}]`,
		},
		// Simple{} (без амперсанта, т.е. структура, а не указатель на структуру)
		// Пришел не ссылочный тип, а значит мы не сможем вернуть результат
		{
			Simple{},
			`{"ID":42,"Username":"rvasily","Active":true}`,
		},
	}
	for idx, item := range cases {
		var tmpData any
		err := json.Unmarshal([]byte(item.JSONData), &tmpData)
		if err != nil {
			t.Fatal(err)
		}
		inType := reflect.ValueOf(item.Result).Type()
		err = i2s(tmpData, item.Result)
		outType := reflect.ValueOf(item.Result).Type()

		if err == nil {
			t.Errorf("[%d] expected error here", idx)
			continue
		}
		if inType != outType {
			t.Errorf("results type not match\nGot:\n%#v\nExpected:\n%#v", outType, inType)
		}
	}
}
