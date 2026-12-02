package sdk

import "context"

func (v *dcmProjects) ShowParameters(ctx context.Context, id SchemaObjectIdentifier) ([]*Parameter, error) {
	return v.client.Parameters.ShowParameters(ctx, dcmProjectShowParametersOptions(id))
}

func dcmProjectShowParametersOptions(id SchemaObjectIdentifier) *ShowParametersOptions {
	return &ShowParametersOptions{
		In: &ParametersIn{
			Object: &ParametersInObject{ObjectType: ObjectTypeDcmProject, Name: id},
		},
	}
}

func (r *CreateDcmProjectRequest) GetName() SchemaObjectIdentifier {
	return r.name
}
