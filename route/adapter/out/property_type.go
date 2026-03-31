package out

import (
	"github.com/NimoTech/NimoOS-MessageBus/codegen"
	"github.com/NimoTech/NimoOS-MessageBus/model"
)

func PropertyTypeAdapter(propertyType model.PropertyType) codegen.PropertyType {
	return codegen.PropertyType{
		Name: propertyType.Name,
	}
}
