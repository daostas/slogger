package slogger

import (
	"fmt"
	"reflect"
	"time"
)

// timeForLog Возвращает текущее время в формате "2006-01-02T15:04:05.000000Z07:00"
func timeForLog() (t string) {
	t = time.Now().Format("2006-01-02T15:04:05.000000Z07:00")
	return
}

func getLogString(level logLevel, prefix string, args ...interface{}) (str string) {
	//fmt.Printf("%s %s >> %s %+v\n", level, timeForLog(), prefix, args)
	str = fmt.Sprintf("[%s] [%s] >> %s", level, timeForLog(), prefix)
	for _, arg := range args {
		if arg == nil {
			str += " <nil>"
			continue
		}
		switch t := arg.(type) {
		case error:
			str += fmt.Sprintf(" %v", t)
			continue
		}
		str += " " + stringFromReflectValue(reflect.ValueOf(arg))
	}
	return
}

// stringFromReflectValue Используется методом log для правильного отображения различных типов данных и скрытия некоторых данных, таких как пароли, в структурах
func stringFromReflectValue(v reflect.Value) (str string) {
	val := reflect.Indirect(v)
	switch val.Kind() {
	case reflect.Slice, reflect.Array:
		str += val.Type().String()
		temp := "["
		for i := 0; i < val.Len(); i++ {
			temp += stringFromReflectValue(val.Index(i))
			if i != val.Len()-1 {
				temp += ", "
			}
		}
		temp += "]"
		str += temp
	case reflect.Struct:
		str += val.Type().String()
		str += "{"
		num := val.NumField()
		for i := 0; i < num; i++ {
			flag := false
			name := val.Type().Field(i).Name
			str += name + ":"
			for _, f := range []string{"password", "pass", "authorization", "auth"} {
				if f == name {
					str += "******"
					flag = true
					break
				}
			}

			if !flag {
				str += fmt.Sprintf("%v", val.Field(i))
				//str += fmt.Sprintf("%+v", reflect.Indirect(val.Field(i)))
			}

			if i != num-1 {
				str += " "
			}
		}
		str += "}"
	default:
		str += fmt.Sprintf("%+v", val)
	}
	return
}
