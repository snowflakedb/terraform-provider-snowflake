package gen

import (
	"fmt"
	"log"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot"
	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/ssot/defs"
)

type DataSourceObject struct {
	ssot.Object
}

// variantsOf is the catalog ParametersAcrossLevels reads. Tests replace it with a short list.
var variantsOf = defs.VariantsOf

// ParametersAcrossLevels is true when a variant level adds parameters that ParameterLevel() does not have.
func (obj DataSourceObject) ParametersAcrossLevels() bool {
	all := defs.ParameterDefsForLevels(obj.ShowParametersLevels(variantsOf(obj.Object))...)
	return len(all) > len(defs.ParameterDefsForLevel(obj.ParameterLevel()))
}

func GetAllObjects() []DataSourceObject {
	if len(defs.All()) == 0 {
		log.Fatal("no object definitions registered")
	}
	fmt.Println("data source object definitions:")
	objects := defs.SelectObjects(func(g ssot.Generators) bool { return g.DataSource.Enabled }, selectsForDataSource)
	out := make([]DataSourceObject, 0, len(objects))
	for _, def := range objects {
		fmt.Printf(" - %s\n", def.Name)
		out = append(out, DataSourceObject{Object: def})
	}
	return out
}

// selectsForDataSource takes the base of a plural that has an SDK SHOW. A variant is covered by its base.
func selectsForDataSource(obj ssot.Object) bool {
	return obj.VariantBase() == nil && len(obj.PairedShowColumns()) > 0 && obj.SdkConfig().Show
}
