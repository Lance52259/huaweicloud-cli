# ListTwoFactorLoginHost

This API is used to query the two-factor server list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/two-factor-login/hosts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    required    integer    query    The default value is **10**.
  --offset
    required    integer    query    The default value is **0**.
  --display_name
    optional    string    query    Display name
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --host_name
    optional    string    query    Server name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListTwoFactorLoginHost --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListTwoFactorLoginHost --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "display_name": "value",
    "enterprise_project_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListTwoFactorLoginHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].host_id
    string    Server ID
  data_list.[N].host_name
    string    Server name
  data_list.[N].os_type
    string    OS type. Its value can be:
      - Linux
      - Windows
  data_list.[N].auth_switch
    boolean    Whether to enable two-factor authentication
  data_list.[N].auth_type
    string    Authentication type. The options are as follows:
    - sms: SMS/Email verification
    - code: verification code
  data_list.[N].topic_display_name
    string    Display name
  data_list.[N].topic_urn
    string    Indicates the unique resource ID for the topic.
  data_list.[N].outside_host
    boolean    Whether the machine is external (not from Huawei Cloud)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "auth_switch": false,
      "host_id": "09***d33-04e7-4803-aeeb-2e5b***9d7df",
      "host_name": "cce-test-liuyuan",
      "os_type": "Linux",
      "outside_host": false
    }
  ],
  "total_num": 40
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
