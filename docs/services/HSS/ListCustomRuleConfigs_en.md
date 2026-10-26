# ListCustomRuleConfigs

This API is used to query the custom rule list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/custom/rule/config`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    N/A
    **Range**
    Value range: 10-200
    **Default Value**
    10
  --offset
    optional    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    The default value is **0**.
  --rule_id
    optional    string    query    **Definition**
    Rule ID.
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 36 characters.
    **Default Value**
    N/A
  --rule_name
    optional    string    query    **Definition**
    Rule name
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 64 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListCustomRuleConfigs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListCustomRuleConfigs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "rule_id": "value",
    "rule_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListCustomRuleConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].rule_id
    string    **Definition**
    Rule ID.
    **Range**
    The value can contain 1 to 36 characters.
  data_list.[N].host_num
    integer    **Definition**
    Number of protected servers.
    **Range**
    The value ranges from 1 to 2000000.
  data_list.[N].rule_name
    string    **Definition**
    Rule name
    **Range**
    The value can contain 1 to 64 characters.
  data_list.[N].rule_status
    integer    **Definition**
    Rule status.
    **Range**
    - **0**: disabled
    - **1**: Enabled
  data_list.[N].rule_type
    string    **Definition**
    Rule type.
    **Range**
    - **black_hash**: blacklisted hash
  data_list.[N].auto_block
    integer    **Definition**
    Whether to automatically block alarms.
    **Range**
    - **0**: Alarms are not automatically blocked.
    - **1**: Alarms are automatically blocked.
  data_list.[N].hash_type
    string    **Definition**
    Hash
    **Range**
    - **SHA-256**: sha256sum
    - **MD5**: md5sum
    - **SHA-1**: sha1sum
  data_list.[N].is_all_host
    boolean    **Definition**
    Whether to select all servers.
    **Range**
    - **true**: yes
    - **false**: no
  data_list.[N].create_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
  data_list.[N].update_time
    integer    **Definition**
    Creation time.
    **Range**
    The value range is 0 to 9,223,372,036,854,775,807.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "auto_block": 0,
      "create_time": 1764733845223,
      "hash_type": "SHA-256",
      "host_num": 1,
      "is_all_host": true,
      "rule_id": "102046220483495006208",
      "rule_name": "rule_name1",
      "rule_status": 0,
      "rule_type": "black_hash",
      "update_time": 1764733845223
    }
  ],
  "total_num": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
