package db

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	// "github.com/davecgh/go-spew/spew"
	"github.com/dolphindb/api-go/v3/model"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/data"
)

func TransformDataForm(dataform model.DataForm, framename string) (*data.Frame, error) {

	if dataform == nil {
		frame := data.NewFrame(framename)
		return frame, errors.New("get dataform error")
	}

	// 获取 dataform 的类型
	dataform_type := dataform.GetDataForm()

	switch dataform_type {
	case model.DfTable:
		return transformTable(dataform.(*model.Table), framename), nil
	}
	// 现在只支持转换 Table
	frame := data.NewFrame(framename)
	return frame, errors.New("do not support this dataform. only supports table")
}

func transformTable(table *model.Table, framename string) *data.Frame {
	// columns count
	columns := table.Columns()
	columnnames := table.ColNames

	frame := data.NewFrame(framename)

	// log.DefaultLogger.Info("Frame")
	// log.DefaultLogger.Info(spew.Sdump(frame))

	for i := 0; i < columns; i++ {
		columnData := table.GetColumnByIndex(i)
		columnValues, err := TransformVector(columnData)
		// 如果列转换失败，那就报错，然后不把这一列返回。正常的列依然添加到 Grafana 要返回的数据中，不受影响地被展示。
		if err != nil {
			log.DefaultLogger.Error("column transform error, %v", err)
		} else {
			frame.Fields = append(frame.Fields, data.NewField(columnnames[i], nil, columnValues))
		}
	}

	return frame
}

func TransformDataFormToValues(df model.DataForm) ([]map[string]interface{}, error) {
	// 获取 dataform 的类型
	dataform_type := df.GetDataForm()
	dataform_type_str := df.GetDataFormString()
	// log.DefaultLogger.Debug("Transform to values dataform is %v", dataform_type)

	switch dataform_type {
	case model.DfTable:
		return transformTableToValues(df.(*model.Table))
	case model.DfScalar:
		sc := df.(*model.Scalar).Value()
		dt := df.(*model.Scalar).GetDataType()
		value, err := ConvertValue(sc, dt)
		if err != nil {
			return []map[string]interface{}{}, fmt.Errorf("unable to transform dataform %s to values", dataform_type_str)
		}
		return []map[string]interface{}{
			{"text": fmt.Sprintf("%v", value.Elem()), "value": value.Interface()},
		}, nil
	case model.DfVector, model.DfPair, model.DfSet:
		var slice interface{}
		var vt *model.Vector
		if dataform_type == model.DfPair {
			vt = df.(*model.Pair).Vector
		} else if dataform_type == model.DfSet {
			vt = df.(*model.Set).Vector
		} else {
			vt = df.(*model.Vector)
		}
		slice, err := TransformVector(vt)
		if err != nil {
			return []map[string]interface{}{}, errors.New("unable to transform dataform to values")
		}
		values, err := convertValues(slice)
		if err != nil {
			return []map[string]interface{}{}, errors.New("unable to transform dataform to values")
		}
		return values, nil
	}
	// 兜底逻辑，什么也不返回
	return []map[string]interface{}{}, fmt.Errorf("unable to transform dataform %s to values", dataform_type_str)
}

func transformTableToValues(tb *model.Table) ([]map[string]interface{}, error) {
	if tb.Columns() == 0 {
		return []map[string]interface{}{}, errors.New("table contains no columns")
	}

	// 兼容 Grafana Query 变量协议：支持 __text / __value 双列
	if tb.Columns() > 1 {
		textColIdx, valueColIdx, ok := findTextValueColumns(tb.ColNames)
		if !ok {
			return []map[string]interface{}{}, errors.New("table contains more than one column, only single column or __text/__value columns are supported")
		}

		textColumnData := tb.GetColumnByIndex(textColIdx)
		textColumnValues, err := TransformVector(textColumnData)
		if err != nil {
			return []map[string]interface{}{}, errors.New("unable to transform table text column to values")
		}

		valueColumnData := tb.GetColumnByIndex(valueColIdx)
		valueColumnValues, err := TransformVector(valueColumnData)
		if err != nil {
			return []map[string]interface{}{}, errors.New("unable to transform table value column to values")
		}

		return convertTextValueColumns(textColumnValues, valueColumnValues)
	}

	// 只转换第一列
	columnData := tb.GetColumnByIndex(0)
	columnValues, err := TransformVector(columnData)
	if err != nil {
		return []map[string]interface{}{}, errors.New("unable to transform table to values")
	}
	values := columnValues

	return convertValues(values)
}

func findTextValueColumns(columnNames []string) (textColIdx int, valueColIdx int, ok bool) {
	textColIdx = -1
	valueColIdx = -1

	for i, columnName := range columnNames {
		normalized := strings.ToLower(strings.TrimSpace(columnName))
		if normalized == "__text" {
			textColIdx = i
		}
		if normalized == "__value" {
			valueColIdx = i
		}
	}

	if textColIdx >= 0 && valueColIdx >= 0 {
		return textColIdx, valueColIdx, true
	}

	return -1, -1, false
}

func convertTextValueColumns(textColumnValues interface{}, valueColumnValues interface{}) ([]map[string]interface{}, error) {
	textSlice := reflect.ValueOf(textColumnValues)
	valueSlice := reflect.ValueOf(valueColumnValues)

	if textSlice.Kind() != reflect.Slice || valueSlice.Kind() != reflect.Slice {
		return nil, errors.New("text/value columns must be slices")
	}

	if textSlice.Len() != valueSlice.Len() {
		return nil, errors.New("text/value columns length mismatch")
	}

	result := make([]map[string]interface{}, textSlice.Len())
	for i := 0; i < textSlice.Len(); i++ {
		text := stringifyMetricFindCell(textSlice.Index(i))
		result[i] = map[string]interface{}{
			"text":  text,
			"value": valueSlice.Index(i).Interface(),
		}
	}

	return result, nil
}

// func convert(values interface{}) []map[string]interface{} {
// 	log.DefaultLogger.Debug("Convert table to map")
// 	result := make([]map[string]interface{}, len(values))
// 	for i, v := range values {
// 		result[i] = map[string]interface{}{
// 			"text":  fmt.Sprintf("%v", v), // 将 value 转换为字符串
// 			"value": v,
// 		}
// 	}
// 	return result
// }

func convertValues(columnValues interface{}) ([]map[string]interface{}, error) {
	v := reflect.ValueOf(columnValues)
	if v.Kind() != reflect.Slice {
		return nil, fmt.Errorf("expected a slice, got %T", columnValues)
	}

	result := make([]map[string]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		value := v.Index(i).Interface()
		text := stringifyMetricFindCell(v.Index(i))
		result[i] = map[string]interface{}{
			"text":  text,
			"value": value,
		}
	}
	return result, nil
}

func stringifyMetricFindCell(v reflect.Value) string {
	if !v.IsValid() {
		return ""
	}

	if v.Kind() == reflect.Interface {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}

	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return ""
		}
		return fmt.Sprintf("%v", v.Elem().Interface())
	}

	return fmt.Sprintf("%v", v.Interface())
}
