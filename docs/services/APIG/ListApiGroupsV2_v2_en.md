# ListApiGroupsV2

This API is used to query the API group list.

You can query all API groups in your account as a tenant, or query API groups of all tenants using an administrator account.

- Service: APIG (APIG)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/api-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --id
    optional    string    query    API group ID.
  --limit
    optional    integer    query    Number of items displayed on each page. A value less than or equal to 0 will be automatically converted to 20, and a value greater than 500 will be automatically converted to 500.
  --name
    optional    string    query    API group name.
  --offset
    optional    integer    query    Offset from which the query starts. If the value is less than 0, it is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. Only API group names are supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ListApiGroupsV2/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ListApiGroupsV2/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ListApiGroupsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  groups.[N]
    array<string>    API groups.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "id": "c77f5e81d9cb4424bf704ef2b0ac7600",
      "is_default": 2,
      "name": "api_group_001",
      "on_sell_status": 2,
      "register_time": "2020-07-31T06:55:55Z",
      "remark": "API group 1",
      "sl_domain": "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
      "sl_domain_access_enabled": true,
      "sl_domains": [
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.com",
        "c77f5e81d9cb4424bf704ef2b0ac7600.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-07-31T06:55:55Z",
      "url_domains": [
        {
          "domain": "test.com",
          "id": "e91b83b07744e8eb1872d695ed4743b",
          "is_has_trusted_root_ca": false,
          "ssl_id": "ddsa83b07744e8eb1872d695ed4743b",
          "ssl_infos": [
            {
              "algorithm_type": "RSA",
              "is_has_trusted_root_ca": true,
              "ssl_id": "ddsa83b07744e8eb1872d695ed4743b",
              "ssl_name": "cert_RSA",
              "type": 2
            },
            {
              "algorithm_type": "SM2",
              "is_has_trusted_root_ca": false,
              "ssl_id": "767d93f1b78840bdb9a8e7d46450c64a",
              "ssl_name": "cert_SM2",
              "type": 2
            }
          ],
          "ssl_name": "cert_RSA"
        }
      ]
    },
    {
      "id": "02a8ab3cb2784de5a096852829671ae7",
      "is_default": 2,
      "name": "api_group_002",
      "on_sell_status": 2,
      "register_time": "2020-06-24T15:29:42.421926Z",
      "remark": "API group 2",
      "sl_domain": "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
      "sl_domain_access_enabled": true,
      "sl_domains": [
        "02a8ab3cb2784de5a096852829671ae7.apic.****.com",
        "02a8ab3cb2784de5a096852829671ae7.apic.****.cn"
      ],
      "status": 1,
      "update_time": "2020-06-24T15:29:42.421926Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
