# ShowCcspInstanceInfo

This API is used to query the cryptographic service instance list.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    optional    string    query    Cryptographic service cluster ID.
  --is_normal
    optional    boolean    query    Instance health status.
    - **true**: normal
    - **false**: abnormal
  --limit
    optional    integer    query    Number of returned records. The default value is **10**.
  --name
    optional    string    query    Instance name.
  --offset
    optional    integer    query    Index position. The query starts from the next data record specified by **offset**. The default value is **0**.
  --sort_dir
    optional    string    query    Sorting direction, which can be:
    - **DESC**: descending order (default)
    - **ASC**: ascending order
  --sort_key
    optional    string    query    Sorting attribute, which can be:
    - **create_time**: Time when the instance was created (default)
  --status
    optional    integer    query    Service status of the instance.
    - **enable**: enabled
    - **disable**: disabled
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPCS ShowCcspInstanceInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPCS ShowCcspInstanceInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "is_normal": true,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPCS ShowCcspInstanceInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Number of instances that meet the conditions.
  result.[N].instance_id
    string    Instance ID.
  result.[N].resource_id
    string    CBC resource ID.
  result.[N].instance_name
    string    Instance name.
  result.[N].service_type
    string    Service to which the instance belongs.
  result.[N].cluster_id
    string    ID of the cluster to which the instance belongs.
  result.[N].is_normal
    boolean    Health status of an instance.
  result.[N].status
    string    Service status of the instance.
  result.[N].image_name
    string    Instance image name.
  result.[N].specification
    string    VM specifications of the instance.
  result.[N].az
    string    az
  result.[N].expired_time
    integer    Expiration time.
  result.[N].create_time
    integer    UNIX timestamp when the instance is created, in ms.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "az": "test-az",
      "cluster_id": "f05e0ae4b4bb442c82d4b8a0f16c4f84",
      "create_time": 1752826659000,
      "expired_time": 1755532799000,
      "image_name": "xasj-vMAuth1.0_X86_HCE_build20250717_MAuth3.1.1.1",
      "instance_id": "5e1da516-579a-4ac2-9775-ea6f803a2680",
      "instance_name": "fvgbhnm-0",
      "is_normal": true,
      "resource_id": "373e8aa5-cade-457a-bd97-de13bc7eb058",
      "service_type": "COLLA_SIGN",
      "specification": "s6.large.2",
      "status": "ENABLE"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
