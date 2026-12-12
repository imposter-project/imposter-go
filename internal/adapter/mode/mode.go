// Package mode exposes the runtime mode of the application, determined
// from the environment in which the process is running.
//
// It is a leaf package so that it can be consulted from anywhere,
// including packages that the adapter layer itself depends on.
package mode

import "os"

// EnvLambdaFunctionName is set by the AWS Lambda runtime to the name of
// the function being invoked.
const EnvLambdaFunctionName = "AWS_LAMBDA_FUNCTION_NAME"

// IsLambda reports whether the process is running as an AWS Lambda function.
func IsLambda() bool {
	return os.Getenv(EnvLambdaFunctionName) != ""
}
