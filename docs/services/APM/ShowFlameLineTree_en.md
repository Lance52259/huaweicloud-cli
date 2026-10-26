# ShowFlameLineTree

This API is used to query a line-level flame graph.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/profiling/flame-line-tree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --api
    required    string    body    API URL, for example, **GET_/user/{id}**.
  --from
    required    integer    body    Start time, for example, **1704271204595**.
  --instance_id
    required    integer    body    Instance ID.
  --region
    required    string    body    Region where the instance is deployed.
  --to
    required    integer    body    End time, for example, **1704275169491**.
  --type
    required    string    body    Data type. Options: **CPU** and **LATENCY**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowFlameLineTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowFlameLineTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "api": "value",
    "from": 1,
    "instance_id": 1,
    "region": "value",
    "to": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowFlameLineTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"data\":[\n    100,\n    1000,\n    null,\n    [\n      [\n        700,\n        700,\n        0, \n\t 30, // Line number\n        []\n      ],\n      [\n        200,\n        200,\n        1,\n\t 40, // Line number\n        []\n      ]\n    ]\n  ],\n  \"methods\":[\n    [\n      2, // method id\n      \"com.huawei.foo\",\n      \"SampleService\",\n      \"doService\",\n      \"int,long,String\",\n      true,  // Whether the method is a user method\n      false  // Whether the method is a native method\n    ],\n    [\n      3,\n      \"com.huawei.bar\",\n      \"SampleRemoteCall\",\n      \"sampleCallRemoteProcess\",\n      \"float,int\",\n      true, // Whether the method is a user method\n      false // Whether the method is a native method\n    ]\n  ]}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
