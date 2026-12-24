package ginject

import (
	"fmt"
	"github.com/go-netcore/core"
)

type IExample interface {
	Name() string
}

type Example struct {
	_name string
}

func (t *Example) Ctor() {
	t._name = "default"
}

func (t *Example) CtorName(name string) {
	t._name = name
}

func (t *Example) Name() string {
	return t._name
}

var services IServiceCollection

var provider core.IServiceProvider

func ExampleAddSingleton() {
	// 'services' is instance of IServiceCollection
	// Service type is interface,
	AddSingleton[IExample, *Example](services)
	// Service type is pointer
	AddSingleton[*Example, *Example](services)
}

func ExampleAddSingletonByFactory() {
	// 'services' is instance of IServiceCollection
	// Service type is interface
	AddTransientByFactory[IExample](func(provider core.IServiceProvider) IExample {
		return &Example{}
	}, services)
	// Service type is pointer
	AddTransientByFactory[*Example](func(provider core.IServiceProvider) *Example {
		return &Example{}
	}, services)
}

func ExampleAddScope() {
	// 'services' is instance of IServiceCollection
	// Service type is interface
	AddScope[IExample, *Example](services)
}

func ExampleAddScopeByFactory() {
	// 'services' is instance of IServiceCollection
	// Service type is interface
	AddScopeByFactory[IExample](func(provider core.IServiceProvider) IExample {
		return &Example{}
		// If initialization is required, return core.New[*Example](...)
	}, services)
}

func ExampleAddTransient() {
	// 'services' is instance of IServiceCollection
	// Service type is interface
	AddTransient[IExample, *Example](services)
}

func ExampleAddTransientByFactory() {
	// 'services' is instance of IServiceCollection
	// Service type is interface
	AddTransientByFactory[IExample](func(provider core.IServiceProvider) IExample {
		return &Example{}
	}, services)
}

func ExampleGetService() {
	// 'provider' is instance of IServiceProvider
	exp, ok := GetService[IExample](provider)
	if ok {
		fmt.Println(exp.Name())
	}
}

func ExampleGetRequiredService() {
	// 'provider' is instance of IServiceProvider
	//
	// If there is no registered service of IExample type in the
	// container, throw an exception
	exp := GetRequiredService[IExample](provider)
	fmt.Println(exp.Name())
}

func ExampleGetServices() {
	// 'provider' is instance of IServiceProvider
	exps := GetServices[IExample](provider)
	for _, exp := range exps {
		fmt.Println(exp.Name())
	}
}

func ExampleServiceCollection_AddSingleton() {
	// 'services' is instance of IServiceCollection
	services.AddSingleton(core.TypeOf[IExample](), core.TypeOf[*Example]())
}

func ExampleServiceCollection_AddSingletonByFactory() {
	// 'services' is instance of IServiceCollection
	services.AddSingletonByFactory(core.TypeOf[IExample](), func(iServiceProvider core.IServiceProvider) any {
		return &Example{}
		// If initialization is required, return core.New[*Example](...)
	})
}

func ExampleServiceCollection_AddScope() {
	// 'services' is instance of IServiceCollection
	services.AddScope(core.TypeOf[IExample](), core.TypeOf[*Example]())
}

func ExampleServiceCollection_AddScopeByFactory() {
	// 'services' is instance of IServiceCollection
	services.AddScopeByFactory(core.TypeOf[IExample](), func(iServiceProvider core.IServiceProvider) any {
		return &Example{}
		// If initialization is required, return core.New[*Example](...)
	})
}

func ExampleServiceCollection_AddTransient() {
	// 'services' is instance of IServiceCollection
	services.AddTransient(core.TypeOf[IExample](), core.TypeOf[*Example]())
}

func ExampleServiceCollection_AddTransientByFactory() {
	// 'services' is instance of IServiceCollection
	services.AddTransientByFactory(core.TypeOf[IExample](), func(iServiceProvider core.IServiceProvider) any {
		return &Example{}
		// If initialization is required, return core.New[*Example](...)
	})
}

func ExampleServiceCollection_Replace() {
	// 'services' is instance of IServiceCollection
	services.Replace(core.TypeOf[IExample](), core.TypeOf[*Example](), Singleton)
}

func ExampleServiceCollection_ReplaceByFactory() {
	// 'services' is instance of IServiceCollection
	services.ReplaceByFactory(core.TypeOf[IExample](), func(iServiceProvider core.IServiceProvider) any {
		return &Example{}
		// If initialization is required, return core.New[*Example](...)
	}, Singleton)
}

func ExampleServiceCollection_TryAddByServiceDescriptor() {
	// declare
	descriptor := &ServiceDescriptor{}
	// initialize
	descriptor.Ctor_(core.TypeOf[IExample](), core.TypeOf[*Example](), Transient)
	// 'services' is instance of IServiceCollection, try to add service
	services.TryAddByServiceDescriptor(descriptor)
}

func ExampleServiceCollection_TryAdd() {

}
