package validation_test

import (
    "testing"

    . "github.com/onsi/gomega"

    "github.com/peraponglim112/Pre4/entity"
)


func TestValid(t *testing.T){
    g := NewGomegaWithT(t)

	course := entity.Course{
		CourseName: "Introduction to Go",
		Credit:     3,
		Lecturer:   "Dr. Smith",
		Capacity:   30,	
	}

	ok, err := entity.ValidationCourse(&course)
	g.Expect(ok).To(BeTrue())
	g.Expect(err).To(BeNil())
}

func TestInvalidCoursename (t *testing.T){
	g := NewGomegaWithT(t)
	course := entity.Course{
		CourseName: "",	
		Credit:     3,
		Lecturer:   "Dr. Smith",
		Capacity:   30,	
	}
	ok, err := entity.ValidationCourse(&course)
	g.Expect(ok).To(BeFalse())
	g.Expect(err.Error()).To(Equal("Course name is required"))
}
func TestInvalidCreadit (t *testing.T){
	g := NewGomegaWithT(t)
	course := entity.Course{
		CourseName: "dfsdf",	
		Credit:     40000,
		Lecturer:   "Dr. Smith",
		Capacity:   30,	
	}
	ok, err := entity.ValidationCourse(&course)
	g.Expect(ok).To(BeFalse())
	g.Expect(err.Error()).To(Equal("Credit must be between 1 and 6"))

}
func TestInvalidLecturer (t *testing.T){
	g := NewGomegaWithT(t)
	course := entity.Course{
		CourseName: "dfsdf",	
		Credit:     3,
		Lecturer:   "",
		Capacity:   30,	
	}
	ok, err := entity.ValidationCourse(&course)
	g.Expect(ok).To(BeFalse())
	g.Expect(err.Error()).To(Equal("Lecturer name is required"))

}
func TestInvalidCapacity (t *testing.T){
	g := NewGomegaWithT(t)
	course := entity.Course{
		CourseName: "dfsdf",	
		Credit:     3,
		Lecturer:   "Dr. Smith",
		Capacity:   3000,	
	}
	ok, err := entity.ValidationCourse(&course)
	g.Expect(ok).To(BeFalse())
	g.Expect(err.Error()).To(Equal("Capacity must be greater than 0"))

}


