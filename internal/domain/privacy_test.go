package domain

import (
	"reflect"
	"testing"
	"time"
)

// stringFields returns the path of every field of t whose underlying kind is
// string, walking nested structs and pointers to structs. time.Time is skipped:
// it is a value, not text.
func stringFields(t reflect.Type, prefix string) []string {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	var found []string
	for i := range t.NumField() {
		f := t.Field(i)
		path := prefix + f.Name
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch {
		case ft == reflect.TypeFor[time.Time]():
		case ft.Kind() == reflect.String:
			found = append(found, path+" "+ft.String())
		case ft.Kind() == reflect.Struct:
			found = append(found, stringFields(ft, path+".")...)
		}
	}
	return found
}

// Design: "Privacidad por construcción". An Event carries metadata only; its
// one string-kinded field is the opaque SessionID, never prompt or tool text.
func TestEventHasNoTextFields(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeFor[Event](), reflect.TypeFor[Bucket]()} {
		for _, f := range stringFields(typ, "") {
			if f != "Session domain.SessionID" {
				t.Errorf("%s has a text field %s; only Session domain.SessionID is allowed", typ.Name(), f)
			}
		}
	}
}

// Design: a Notification carries data only; the dbus adapter renders its text
// with the Translator, so no field, however nested, may hold a string.
func TestNotificationHasNoStringFields(t *testing.T) {
	if found := stringFields(reflect.TypeFor[Notification](), ""); len(found) > 0 {
		t.Errorf("Notification has string fields %v, want none", found)
	}
}
