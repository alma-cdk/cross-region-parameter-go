package almacdkcrossregionparameter

import (
	_init_ "github.com/alma-cdk/cross-region-parameter-go/almacdkcrossregionparameter/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/alma-cdk/cross-region-parameter-go/almacdkcrossregionparameter/v2/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Cross-Region SSM Parameter.
// Experimental.
type CrossRegionParameter interface {
	constructs.Construct
	// The tree node.
	// Experimental.
	Node() constructs.Node
	// Returns a string representation of this construct.
	// Experimental.
	ToString() *string
	// Applies one or more mixins to this construct.
	//
	// Mixins are applied in order. The list of constructs is captured at the
	// start of the call, so constructs added by a mixin will not be visited.
	// Use multiple `with()` calls if subsequent mixins should apply to added
	// constructs.
	//
	// Returns: This construct for chaining.
	// Experimental.
	With(mixins ...constructs.IMixin) constructs.IConstruct
}

// The jsii proxy struct for CrossRegionParameter
type jsiiProxy_CrossRegionParameter struct {
	internal.Type__constructsConstruct
}

func (j *jsiiProxy_CrossRegionParameter) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}


// Define a new Cross-Region SSM Parameter.
//
// Example:
//   new CrossRegionParameter(this, 'SayHiToSweden', {
//     region: 'eu-north-1',
//     name: '/parameter/path/message',
//     description: 'Some message for the Swedes',
//     value: 'Hej då!',
//   });
//
// Experimental.
func NewCrossRegionParameter(scope constructs.Construct, name *string, props *CrossRegionParameterProps) CrossRegionParameter {
	_init_.Initialize()

	if err := validateNewCrossRegionParameterParameters(scope, name, props); err != nil {
		panic(err)
	}
	j := jsiiProxy_CrossRegionParameter{}

	_jsii_.Create(
		"@alma-cdk/cross-region-parameter.CrossRegionParameter",
		[]interface{}{scope, name, props},
		&j,
	)

	return &j
}

// Define a new Cross-Region SSM Parameter.
//
// Example:
//   new CrossRegionParameter(this, 'SayHiToSweden', {
//     region: 'eu-north-1',
//     name: '/parameter/path/message',
//     description: 'Some message for the Swedes',
//     value: 'Hej då!',
//   });
//
// Experimental.
func NewCrossRegionParameter_Override(c CrossRegionParameter, scope constructs.Construct, name *string, props *CrossRegionParameterProps) {
	_init_.Initialize()

	_jsii_.Create(
		"@alma-cdk/cross-region-parameter.CrossRegionParameter",
		[]interface{}{scope, name, props},
		c,
	)
}

// Checks if `x` is a construct.
//
// Use this method instead of `instanceof` to properly detect `Construct`
// instances, even when the construct library is symlinked.
//
// Explanation: in JavaScript, multiple copies of the `constructs` library on
// disk are seen as independent, completely different libraries. As a
// consequence, the class `Construct` in each copy of the `constructs` library
// is seen as a different class, and an instance of one class will not test as
// `instanceof` the other class. `npm install` will not create installations
// like this, but users may manually symlink construct libraries together or
// use a monorepo tool: in those cases, multiple copies of the `constructs`
// library can be accidentally installed, and `instanceof` will behave
// unpredictably. It is safest to avoid using `instanceof`, and using
// this type-testing method instead.
//
// Returns: true if `x` is an object created from a class which extends `Construct`.
// Experimental.
func CrossRegionParameter_IsConstruct(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCrossRegionParameter_IsConstructParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@alma-cdk/cross-region-parameter.CrossRegionParameter",
		"isConstruct",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CrossRegionParameter) ToString() *string {
	var returns *string

	_jsii_.Invoke(
		c,
		"toString",
		nil, // no parameters
		&returns,
	)

	return returns
}

func (c *jsiiProxy_CrossRegionParameter) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		c,
		"with",
		args,
		&returns,
	)

	return returns
}

