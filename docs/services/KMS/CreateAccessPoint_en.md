# CreateAccessPoint

This API is used to create an access point.

- Service: KMS (KMS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/kms/access-points`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_point_name
    required    string    body    **Definition**
    Access point name
    **Constraints**
    The value must match the regular expression **^[a-zA-Z0-9:/_-]{1,255}$**.
    **Range**
    1-255
    **Default Value**
    N/A
  --keyspace_id
    required    string    body    **Definition**
    ID of the trusted key space to which the access point belongs.
    **Constraints**
    The value is in UUID format and must match the regular expression **^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$**.
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    integer    body    **Definition**
    Access point type
    **Constraints**
    N/A
    **Range**
    - **1**: ECS
    - **2**: CCE
    - **3**: Custom
    **Default Value**
    N/A
  --cluster_id
    optional    string    body    **Definition**
    CCE cluster ID. This parameter is mandatory when you create a CCE access point.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Access point description
    **Constraints**
    N/A
    **Range**
    1-255
    **Default Value**
    N/A
  --identity
    optional    string    body    **Definition**
    Access point ID
    **Constraints**
    For an ECS access point, enter the value of **ecs_id**.
    For a CCE access point, enter the public key information of the CCE cluster.
    For a custom access point, you do not need to specify this parameter. When a custom access point is created, a key pair is generated. You can download the private key and use it for signature, which will be verified by the server.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud KMS CreateAccessPoint --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud KMS CreateAccessPoint --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_point_name": "123",
    "cluster_id": "string",
    "description": "string",
    "identity": "7584dfc9-461b-4f4e-8d2f-6f55052363f4",
    "keyspace_id": "9af20007-2435-4780-a2ee-e381b72d6bb8",
    "type": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud KMS CreateAccessPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  access_point_id
    string    **Definition**
    ID of the created access point
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_point_id": "2f272d65-3f86-4b5e-a460-da4e184cb3e5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
