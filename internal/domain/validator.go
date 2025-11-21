package domain

import (
	"fmt"
	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func FormatValidateError(err error) map[string]string {
	errors := make(map[string]string)
	validationErrs := err.(validator.ValidationErrors)

	fmt.Println("b")
	fmt.Println(validationErrs[0], "s")
	fmt.Println(validationErrs[1], "m")
	fmt.Println(errors, "y")

	for i := 0; i < len(validationErrs); i++ {
		field := validationErrs[i].Field()
		tag := validationErrs[i].Tag()
		param := validationErrs[i].Param()

		switch tag {
		case "required":
			errors[field] = fmt.Sprintf("The field %s must be filled", field)
		case "min":
			errors[field] = fmt.Sprintf("The field %s can only contain a minimum of %s characters.", field, param)
		case "max":
			errors[field] = fmt.Sprintf("The field %s can only contain a maximum of %s characters", field, param)
		case "email":
			errors[field] = fmt.Sprintf("The field %s can only contain email", field)
		default:
			errors[field] = fmt.Sprintf("The field %s isnt valid", field)
		}
	}

	fmt.Println(errors)

	return errors

}
