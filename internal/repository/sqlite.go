package repository

import (
	"errors"
	"time"
)


var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")

var tz = time.FixedZone("UTC+5", 5*60*60)
