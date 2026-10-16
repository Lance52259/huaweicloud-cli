# ListDictionaries

This API is used to obtain the dictionary list.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/setting/dictionaries`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_code
    required    string    query    **Definition**
    Dictionary group.
    **Constraints**
    N/A
    **Range**
    - **featureSwitch**: page feature switch
    
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --code
    optional    string    query    **Definition**
    Dictionary item code, which is unique under **group_code**.
    **Constraints**
    N/A
    **Range**
    Length: 1 to 64 characters
    
    **Default Value**
    N/A
  --scene
    optional    string    query    **Definition**
    Application scenario. (Ignore it if there is only one scenario.)
    **Constraints**
    N/A
    **Range**
    - **hws**: Chinese mainland website
    - **hec-hk**: International website
    
    **Default Value**
    N/A
```

## Examples

1. Run `hcloud HSS ListDictionaries --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListDictionaries --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "code": "value",
    "group_code": "value",
    "limit": 1,
    "offset": 1,
    "scene": "value"
  }
}
```

```bash
hcloud HSS ListDictionaries --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].code
    string    **Definition**
    Dictionary code.
    **Range**
    Length: 1 to 256 characters
  data_list.[N].value
    string    **Definition**
    Dictionary value (single value)
    **Range**
    Length: 1 to 65535 characters
  data_list.[N].values.[N]
    array<string>    **Definition**
    Dictionary values (multiple values)
    **Range**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "code": "cmw-zookeeper-ndr-02",
      "value": "[{ccc}]",
      "values": [
        "47D7D20274DB309495ADFBC7A74FA8AB",
        "47D7D20274DB309495ADFBC7A74FA8AB"
      ]
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
