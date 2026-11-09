# CreateVpc

This API is used to create a VPC.

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/vpcs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc.cidr
    required    string    body    Available VPC CIDR blocks.
    Value range:
    −10.0.0.0/8-10.255.255.240/28
    −172.16.0.0/12-172.31.255.240/28
    −192.168.0.0/16-192.168.255.240/28
    The value must be in CIDR format, for example, 192.168.0.0/16.
  --vpc.name
    required    string    body    VPC name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --dry_run
    optional    boolean    body    Whether to only check the request.
    The value can be:
    -true: A check request will be sent and no VPC will be created. Check items include mandatory parameters, request format, and constraints. If the check fails, an error will be returned. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a VPC will be created.
  --vpc.description
    optional    string    body    Provides supplementary information about the VPC.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --vpc.enterprise_project_id
    optional    string    body    Enterprise project ID. When creating a VPC, associate the enterprise project ID with the VPC.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  --vpc.tags.[N].key
    optional    string    body    1. Tag key.
    2. A tag key contains a maximum of 36 Unicode characters. A tag key cannot be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  --vpc.tags.[N].value
    optional    string    body    1. Tag value
    2. A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC CreateVpc/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC CreateVpc/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "vpc": {
      "cidr": "string",
      "description": "string",
      "enterprise_project_id": "string",
      "name": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC CreateVpc/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  vpc.id
    string    VPC ID, which uniquely identifies the VPC.
    The value is in UUID format with hyphens (-).
  vpc.name
    string    VPC name.
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  vpc.description
    string    Provides supplementary information about the VPC.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  vpc.cidr
    string    Available VPC CIDR blocks.
    The value can be:
    - 10.0.0.0/8-10.255.255.240/28
    - 172.16.0.0/12-172.31.255.240/28
    - 192.168.0.0/16-192.168.255.240/28
    If cidr is not specified, the default value is "".
    The value must be in IPv4 CIDR format, for example, 192.168.0.0/16.
  vpc.extend_cidrs.[N]
    array<string>    Secondary CIDR blocks of VPCs.
    The value can be:
    Currently, only IPv4 CIDR blocks are supported.
  vpc.status
    string    VPC status.
    The value can be PENDING (indicates that the VPC is being created) or ACTIVE (indicates that the VPC is created successfully).
  vpc.project_id
    string    ID of the project to which the VPC belongs
  vpc.enterprise_project_id
    string    ID of the enterprise project to which the VPC belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  vpc.created_at
    string    Time when the VPC is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  vpc.updated_at
    string    Time when the VPC is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  vpc.cloud_resources.[N].resource_type
    string    Resource type
  vpc.cloud_resources.[N].resource_count
    integer    Number of resources
  vpc.tags.[N].key
    string    1. Tag key.
    2. A tag key contains a maximum of 36 Unicode characters. A tag key cannot be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  vpc.tags.[N].value
    string    1. Tag value
    2. A tag value contains a maximum of 43 Unicode characters and can be left blank. It cannot contain non-printable ASCII characters (0–31) or the following special characters: asterisks (*), left angle brackets (<), right angle brackets (>), backslashes (\), or equal signs (=).
  vpc.block_service_endpoint_states
    string    Definition: By default, resources in a VPC can access service endpoints over a private network. Enabling this function disables private network access. 
    Cloud services, including SWR, LTS, HSS, AOM, APM, OBS, and API Gateway, cannot be accessed.
    Range:
    off: disabled
    on: enabled
  vpc.enable_network_address_usage_metrics
    boolean    Definition: Whether to monitor the IPv4 address usage of all subnets in a VPC.
    Range:
    true: enabled
    false: disabled
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "84eb4f775d66dd916db121768ec55626",
  "vpc": {
    "cidr": "192.168.0.0/16",
    "cloud_resources": [
      {
        "resrource_count": 1,
        "resrource_type": "routetable"
      }
    ],
    "created_at": "2018-03-23T09:26:08",
    "description": "description-test",
    "enterprise_project_id": "0",
    "extend_cidrs": [
      "21.8.0.0/16"
    ],
    "id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
    "name": "name-test",
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "status": "PENDING",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "updated_at": "2018-08-24T08:49:53"
  }
}
```
### Successful response example (HTTP 202)

```json
{
  "error_code": "SYS.202",
  "error_msg": "Request validation has been passed with dry run...",
  "request_id": "84eb4f775d66dd916db121768ec55626"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "SYS.400",
  "error_msg": "Params is invalid",
  "request_id": "84eb4f775d66dd916db121768ec55626"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
