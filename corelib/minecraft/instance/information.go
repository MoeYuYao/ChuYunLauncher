package instance

type IInstanceAssemblyServiceProvider interface{
	GetInfo() (info InstanceAssemblyInfo, err error);
}

type InstanceVersion struct{
	Major int
	Minor int
	Patch int
	Build int
}

type InstanceAssemblyInfo struct{
	Name string
	Version InstanceVersion
}



type InstanceInfo struct{
	Path string
	Name string
	Version InstanceVersion

}