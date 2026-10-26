# ListRaspPolicies

This API is used to query the protection policy list. It queries the protection policy information, including the protection policy name, detection rule, and number of associated servers.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    required    string    header    region id
  --enterprise_project_id
    optional    string    query    Enterprise project ID. To query all enterprise projects, set this parameter to **all_granted_eps**.
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is **10**.
  --offset
    optional    integer    query    Offset, which specifies the start position of the record to be returned. The value must be a number no less than 0. The default value is **0**.
  --os_type
    optional    string    query    OS type. Its value can be:
    - Linux
    - Windows
  --policy_name
    optional    string    query    Policy Name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListRaspPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListRaspPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "os_type": "value",
    "policy_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListRaspPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].policy_id
    string    Policy ID
  data_list.[N].policy_name
    string    Policy name
  data_list.[N].os_type
    string    OS type
  data_list.[N].host_num
    integer    Associated servers
  data_list.[N].rule_name
    string    Detection feature rule name, which is separated by commas (,).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "host_num": 0,
      "os_type": "Windows",
      "policy_id": "f3eddd3f-****-4867-88d2-********",
      "policy_name": "test2",
      "rule_name": "CMDI,File********8,ExpressionInject"
    }
  ],
  "total_num": 20
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
