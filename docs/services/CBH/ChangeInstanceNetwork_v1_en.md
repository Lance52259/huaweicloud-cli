# ChangeInstanceNetwork

This API is used to modify CBH instance network settings.

- Service: CBH (CBH)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cbs/{{server_id}}/network/change`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    CBH instance ID, in the UUID format.
  --nics.[N].subnet_id
    required    string    body    Subnet ID, which consists of letters, digits, and underscores (_).
  --security_groups.[N].id
    required    string    body    Security group ID, which consists of letters, digits, and underscores (_).
  --type
    required    string    body    CBH instance status. The value can be: 
    - **create**: The instance is being created.
    - **renewals**: The instance is being renewed.
    - **change**: The instance specifications are being upgraded.
  --nics.[N].ip_address
    optional    string    body    IP address. If the value of this parameter is left blank or is set to an empty string, the IP address is automatically assigned.
  --server_id
    optional    string    body    CBH instance ID. This parameter is mandatory when the status is **renewals** or **change**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CBH ChangeInstanceNetwork/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CBH ChangeInstanceNetwork/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "string",
        "subnet_id": "string"
      }
    ],
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "server_id": "string",
    "type": "string"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CBH ChangeInstanceNetwork/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    boolean    CBH instance network status The CBH instance network is normal when all of the three are true. If any of them is false, the network is abnormal.
  security_grp_status
    boolean    CBH instance security group status.
     - **true**: The status is normal.
     - **false**: The status is abnormal.
  firewall_status
    boolean    CBH instance firewall status.
     - **true**: The status is normal.
     - **false**: The status is abnormal.
  public_eip_status
    boolean    CBH instance EIP status.
     - **true**: The status is normal.
     - **false**: The status is abnormal.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_status": false,
  "public_eip_status": true,
  "security_grp_status": true,
  "status": false
}
```
### Error response example (HTTP 400)

```json
{
  "description": "The request parameter is invalid.",
  "error_code": 400
}
```
### Error response example (HTTP 401)

```json
{
  "description": "Failed to verify the token.",
  "error_code": 401
}
```
### Error response example (HTTP 403)

```json
{
  "description": "Permissions required.",
  "error_code": 403
}
```
### Error response example (HTTP 404)

```json
{
  "description": "CBH instances not found.",
  "error_code": 404
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
