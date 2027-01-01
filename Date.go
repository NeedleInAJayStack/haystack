package haystack

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Date models a date (day in year) tag value.
type Date struct {
	year  int
	month int
	day   int
}

// NewDate creates a new Date object. The values are not validated for correctness.
func NewDate(year int, month int, day int) Date {
	return Date{
		year:  year,
		month: month,
		day:   day,
	}
}

// NewDateFromIso creates a Date object from a string in the format: "YYYY-MM-DD"
func NewDateFromIso(str string) (Date, error) {
	parts := strings.Split(str, "-")
	if len(parts) != 3 {
		return Date{}, errors.New("date must be formatted as YYYY-MM-DD: " + str)
	}

	year, yearErr := strconv.Atoi(parts[0])
	if yearErr != nil {
		return NewDate(0, 0, 0), yearErr
	}
	month, monthErr := strconv.Atoi(parts[1])
	if monthErr != nil {
		return NewDate(0, 0, 0), monthErr
	}
	day, dayErr := strconv.Atoi(parts[2])
	if dayErr != nil {
		return NewDate(0, 0, 0), dayErr
	}

	return NewDate(year, month, day), nil
}

// Year returns the years of the object.
func (date Date) Year() int {
	return date.year
}

// Month returns the numerical month of the object.
func (date Date) Month() int {
	return date.month
}

// Day returns the day-of-month of the object.
func (date Date) Day() int {
	return date.day
}

// ToZinc representes the object as: "YYYY-MM-DD"
func (date Date) ToZinc() string {
	return date.toIso()
}

// MarshalJSON represents the object as: {"_kind":"date","val":"YYYY-MM-DD"}
func (date Date) MarshalJSON() ([]byte, error) {
	return marshalKindVal("date", date.toIso())
}

// UnmarshalJSON decodes the Haystack JSON representation of a Date.
func (date *Date) UnmarshalJSON(buf []byte) error {
	val, err := unmarshalVal(buf)
	if err != nil || val == nil {
		return err
	}
	typed, ok := val.(Date)
	if !ok {
		return typeError("Date", val)
	}
	*date = typed
	return nil
}

func dateFromJSON(obj map[string]interface{}) (Date, error) {
	val, err := stringField(obj, "val")
	if err != nil {
		return Date{}, err
	}
	return NewDateFromIso(val)
}
func (date Date) toIso() string {
	result := ""
	result = result + fmt.Sprintf("%d", date.year) + "-"
	if date.month < 10 {
		result = result + "0"
	}
	result = result + fmt.Sprintf("%d", date.month) + "-"
	if date.day < 10 {
		result = result + "0"
	}
	result = result + fmt.Sprintf("%d", date.day)
	return result
}

func (date Date) equals(otherDate Date) bool {
	return date.year == otherDate.year &&
		date.month == otherDate.month &&
		date.day == otherDate.day
}
