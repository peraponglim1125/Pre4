package entity

import "github.com/asaskevich/govalidator"

type Course struct {
    CourseName string  `valid:"required~Course name is required"`
    Credit     int     `valid:"range(1|6)~Credit must be between 1 and 6"`
    Lecturer   string   `valid:"required~Lecturer name is required"`
    Capacity   int    `valid:"range(1|99)~Capacity must be greater than 0"`
}

func ValidationCourse(course *Course) (bool, error) {
	return govalidator.ValidateStruct(course)
}