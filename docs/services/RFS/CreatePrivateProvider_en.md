# CreatePrivateProvider

CreatePrivateProvider

Create an empty private provider. If the user provides both provider_version and function_graph_urn, upon creating a private provider, a corresponding private provider version is also created within the private provider.
  * Private providers allow users to register customized providers into RFS for their own use only.
  * If the private provider with the same name already exists, 409 is returned.
  * The provider_version must follow the Semantic Version and is customized by the user.
  * In this API, provider_version and function_graph_urn must be provided together. If only one of the parameters is provided, 400 is returned.
  * RFS only performs a shallow validation on function_graph_urn, verifying compliance with regular rules and presence within valid region. However, no comprehensive validations are performed, including validation of user permissions or existence, etc.
  * This API returns the provider_source field, formatted as "huawei.com/private-provider/{provider_name}". For more details on the use of provider_name and provider_source in templates, see the description below.
  * If the user wants to use a provider whose name does not contain uppercase English character, the provider_source field can be specified as the source parameter in required_providers defined in the template as shown below.
  * If the user wants to use a provider whose name contains uppercase English character, the provider_name needs to be completely converted into lowercase English. At the same time, users can either use the provider_source parameter returned by the API in the template, or use "huawei.com/private-provider" as the fixed prefix in the template, and construct the provider_source parameter according to the original provider_name in uppercase English.
  * When using this private provider, if the user wants RFS to use the IAM Agency to call FG and OBS, they can provide the Agency information when creating the private provider. This Agency will apply to all versions of the private provider. Only one of provider_agency_name or provider_agency_urn can be provided. It is recommended that users provide provider_agency_urn when using a trust agency. provider_agency_name can only accept the name of common agency. If a name of trust agency is provided, the deployment of the stack using the private provider will fail.
Taking HCL template as an example, the syntax for using a private provider in the template is as follows:
```
Provider "{provider_name}" {
  source = "{provider_source}"
  version = "{provider_version}"
}
```

Taking JSON template as an example, the syntax for using a private provider in the template is as follows:
```
{
  "terraform":{
    "required_providers":[
      {
        "{provider_name}":{
          "source":"{provider_source}",
          "version":"{provider_version}"
        }
      }
    ]
  }
}
```

When RFS supports users to use the Event function in FunctionGraph (hereinafter referred to as FG) to run private providers, we establish a set of detailed integration guidelines to ensure successful interaction between RFS and private providers.
About the use of FG's Event functions, please refer to the official website documentation: https://support.huaweicloud.com/productdesc-functiongraph/functiongraph_02_1002.html.
Users need to implement a set of corresponding methods in the Event function, according to the following rules:
  1. Users are required to initiate an HTTP Server in FG, intended to accept HTTP requests from RFS. The request path is fixed to "/provider" with "POST" request method. RFS defines the format of the HTTP request body as follows:
        ```
        {
          "method_name": String,
          "request_data": String,
          "context":{
            "session_id": String,
            "config_data": String
          }
        }
        ```

     The Event function of FG provided by users should be able to receive the above request. Otherwise, it fails to invoke the private provider.
  2. The following is a detailed explanation of how to use the parameters in the request body to achieve successful interaction between FG and RFS:
     "method_name": RFS expects the gRPC method name invoked in FG's Event function. In the request body, RFS selects one of the following methods for delivery each time according to the actual business scene. Each method name needs to correspond one-to-one with the native gRPC method in the provider. After receiving a request with one certain method name, FG's Event function should call the corresponding private provider's native gRPC method to implement the processing logic for resources.
     Please refer to the native gRPC protocol provided in the provider: tfplugin5.proto and grpc_controller.proto. The list of method name is as follows:
        ```
        tfplugin5.proto: 
          "/tfplugin5.Provider/GetSchema"
          "/tfplugin5.Provider/PrepareProviderConfig"
          "/tfplugin5.Provider/ValidateResourceTypeConfig"
          "/tfplugin5.Provider/ValidateDataSourceConfig"
          "/tfplugin5.Provider/UpgradeResourceState"
          "/tfplugin5.Provider/Configure"
          "/tfplugin5.Provider/ReadResource"
          "/tfplugin5.Provider/PlanResourceChange"
          "/tfplugin5.Provider/ApplyResourceChange"
          "/tfplugin5.Provider/ImportResourceState"
          "/tfplugin5.Provider/ReadDataSource"
          "/tfplugin5.Provider/Stop"
        grpc_controller.proto: 
          "/plugin.GRPCController/Shutdown"
        ```
     "request_data": The request data of each method in the Event function passed by RFS to FG. In each method, the request_data needs to be decoded using base64 first, and then passed in as the input of the private provider's gRPC method.
     "config_data": Used for initialization before provider handles actual requests. If the config_data in the context is not empty, FG's Event function needs to first invoke the /tfplugin5.Provider/Configure method with config_data as input for initialization, and then invoke the corresponding method according to method_name to get the response.
     "session_id": Indicates whether the request comes from the same batch of tasks in the same template.The same session_id means that the request comes from the same batch of orchestration tasks in the same template.
     Note: The same provider process started by users cannot accept multiple requests from RFS. RFS recommends that users start a new process to handle related requests every time.
  3. The request response implemented in FG's Event function should be returned in a fixed format. The format of the response body is as follows. The successful response code is fixed at 200. Any other response codes are regarded as failed requests and cause the deployment failure.
        ```
        {
          "response_data": String,
          "error": String
        }
        ```
     "response_data": The response data returned by invoking the gRPC method of the private provider. In FG's Event function, the response returned by the gRPC method needs to be base64 encoded and returned.
     "error": Error message returned by invoking gRPC method.
  4. The user needs to configure the async notification for FG event functions. For gRPC requests related to reads that do not involve resource operations, RFS defaults to calling FG synchronously. For gRPC requests related to writes that involve resource operations, RFS defaults to calling FG asynchronously.
     The following gRPC requests are called synchronously by default:
        ```
        tfplugin5.proto:
          "/tfplugin5.Provider/GetSchema"
          "/tfplugin5.Provider/PrepareProviderConfig"
          "/tfplugin5.Provider/ValidateResourceTypeConfig"
          "/tfplugin5.Provider/ValidateDataSourceConfig"
          "/tfplugin5.Provider/UpgradeResourceState"
          "/tfplugin5.Provider/Configure"
          "/tfplugin5.Provider/ReadResource"
          "/tfplugin5.Provider/ImportResourceState"
          "/tfplugin5.Provider/ReadDataSource"
        ```
     The following gRPC requests are called asynchronously by default:
        ```
        tfplugin5.proto:
          "/tfplugin5.Provider/PlanResourceChange"
          "/tfplugin5.Provider/ApplyResourceChange"
          "/tfplugin5.Provider/Stop"
        grpc_controller.proto:
          "/plugin.GRPCController/Shutdown"
        ```
     Currently, the target service for success and failure notification of FG asynchronous configuration only supports OBS. If the user enables persists the asynchronous invocation status, RFS will poll FG to retrieve the list of asynchronous invocations to check the status of the asynchronous invocation. Otherwise, it will poll OBS to check if there are results of asynchronous invocation to determine the status.
     For synchronous invocations, RFS blocks and waits for FG to return the invocation result. For asynchronous invocations, RFS retrieves the result from the OBS bucket after determining that the asynchronous invocation has completed.

**Constraints and Limitations: **
  1. The private provider is defined and provided to RFS by the users. RFS does not verify its internal logic.
  2. RFS does not manage the lifecycle of private providers. If a stack deployment encounters issues due to the absence or malfunction of a private provider, RFS does not provide a resolution.
  3. RFS does not ensure the information security of private providers. If a stack deployed using a private provider contains sensitive data in the template and results in leakage to third-party resources, RFS does not take any responsibilities.
  4. Network factors are taken into account during the invocation of private providers, increasing the probability of deployment failure for private providers. If deployment fails due to network issues, users can implement retry operations.
  5. RFS synchronously calls a set of read-related gRPC methods defined in FG by users. Each of these method needs to complete execution within 30 seconds to minimize the probability of failure.
  6. Only fixed private provider versions in templates are supported, and the expressions of loose versions such as >, >=, <, <=, ~> are not supported.

- Service: RFS (RFS)
- API Version: v1
- Request: `POST /v1/private-providers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --Client-Request-Id
    required    string    header    Unique request ID. It is specified by a user and is used to locate a request. UUID is recommended.
  --provider_name
    required    string    body    Private provider name. The name is unique within its domain (domain_id) and region. Only letters, digits, and hyphens (-) are allowed. The name only supports starting and ending with lowercase English and numbers.
    
    Following the HCL best practices, provider name is recommended to be the local name of the private provider defined in the template.
    
    CreatePrivateProvider API also uses "huawei.com/private-provider" as the fixed prefix and returns the provider_source value in the form of "huawei.com/private-provider/{provider_name}". For more details on the use of provider_name and provider_source in templates, see the API description of CreatePrivateProvider API.
  --function_graph_urn
    optional    string    body    Uniform resource identifier for FunctionGraph methods, it can be used to uniquely identify FunctionGraph methods. Only supports the function graph urns in the same region as RFS. If provided in other regions, 400 is returned.
    
    For more detail about this parameter, please refer to the official documentation: https://support.huaweicloud.com/api-functiongraph/functiongraph_06_0102.html
  --provider_agency_name
    optional    string    body    The Name of IAM Agency bound to the customized provider, at most one of provider_agency_name or provider_agency_urn should be provided.
  --provider_agency_urn
    optional    string    body    The Urn of IAM Agency bound to the customized provider, at most one of provider_agency_name or provider_agency_urn should be provided.
  --provider_description
    optional    string    body    Description of a private provider. It can be used by customers to identify their own private providers.
  --provider_version
    optional    string    body    Private provider version. The version number follows the Semantic Version and is customized by the user.
  --version_description
    optional    string    body    The Description of the private provider version. It can be used by users to identify and manage private provider versions. Note: The private provider version is immutable, so the description cannot be updated. If it needs to be updated, please delete private provider version and rebuild it.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RFS CreatePrivateProvider --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RFS CreatePrivateProvider --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "function_graph_urn": "string",
    "provider_agency_name": "string",
    "provider_agency_urn": "string",
    "provider_description": "string",
    "provider_name": "string",
    "provider_version": "string",
    "version_description": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RFS CreatePrivateProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  provider_id
    string    Unique ID of a private provider.
    
    It is a UUID generated by RFS when a private provider is created.
    
    Private provider names are unique only at one specific time, so you can create a private provider named helloWorld and another private provider with the same name after deleting the first one.
    
    For parallel development in a team, users may want to ensure that the private provider they operate is the one created by themselves, not the one with the same name created by other teammates after deleting the previous one. Therefore, they can use this ID for strong matching.
    
    RFS ensures that the ID of each private provider is different and does not change with updates. If the provider_id value is different from the current private provider ID, 400 is returned.
  provider_source
    string    When users use private providers and define required_providers information in the template, they need to specify the source using provider_source value.
    
    Provider source is spliced in the form of "huawei.com/private-provider/{provider_name}". For more details on the use of provider_name and provider_source in templates, see the API description of CreatePrivateProvider.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "provider_id": "1b15e005-bdbb-4bd7-8f9a-a09b6774b4b3",
  "provider_source": "huawei.com/private-provider/my-hello-world-provider-name"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 429)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
