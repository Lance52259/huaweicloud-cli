# ShowMappingFunction

This API is used to query functions used for classifications and mappings.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/mappings/functions`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Range**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowMappingFunction/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    **Definition**
    Error code.
    **Range**
    N/A
  message
    string    **Definition**
    Error description.
    **Range**
    N/A
  data
    object    Data of the categorical mapping function.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "00000000",
  "data": "{\"compare_list\":[{\"name\":\"StartWith\",\"classify\":\"STRING\",\"compare_func\":\"StartWith\",\"description\":\"StartWith\",\"example\":null},{\"name\":\"Equals\",\"classify\":\"STRING\",\"compare_func\":\"Equals\",\"description\":null,\"example\":null},{\"name\":\"InList\",\"classify\":\"NORMAL\",\"compare_func\":\"InList\",\"description\":\"InList\",\"example\":null},{\"name\":\"Contains\",\"classify\":\"STRING\",\"compare_func\":\"Contains\",\"description\":\"Contains\",\"example\":null},{\"name\":\"Lt\",\"classify\":\"NUMBER\",\"compare_func\":\"Lt\",\"description\":\"Lt\",\"example\":null},{\"name\":\"Gte\",\"classify\":\"NUMBER\",\"compare_func\":\"Gte\",\"description\":\"Gte\",\"example\":null},{\"name\":\"Lte\",\"classify\":\"NUMBER\",\"compare_func\":\"Lte\",\"description\":\"Lte\",\"example\":null},{\"name\":\"EndWith\",\"classify\":\"STRING\",\"compare_func\":\"EndWith\",\"description\":\"EndWith\",\"example\":null},{\"name\":\"Gt\",\"classify\":\"NUMBER\",\"compare_func\":\"Gt\",\"description\":\"Gt\",\"example\":null}],\"operation_list\":[{\"name\":\"Add\",\"classify\":\"NUMBER\",\"description\":\"Add\",\"example\":null,\"operation_func\":\"Add\",\"params\":[{\"key\":\"by\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"FetchRawData\",\"classify\":\"NORMAL\",\"description\":\"FetchRawData\",\"example\":null,\"operation_func\":\"FetchRawData\",\"params\":[{\"key\":\"rule\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"ObjectListMapping\",\"classify\":\"NORMAL\",\"description\":\"ObjectListMapping\",\"example\":null,\"operation_func\":\"ObjectListMapping\",\"params\":[{\"key\":\"mapping\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"JoinAsList\",\"classify\":\"NUMBER\",\"description\":\"JoinAsList\",\"example\":null,\"operation_func\":\"JoinAsList\",\"params\":[{\"key\":\"field\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Concat\",\"classify\":\"STRING\",\"description\":\"Concat\",\"example\":null,\"operation_func\":\"Concat\",\"params\":[{\"key\":\"prefix\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"suffix\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":false}]},{\"name\":\"JoinAsString\",\"classify\":\"NUMBER\",\"description\":\"JoinAsString\",\"example\":null,\"operation_func\":\"JoinAsString\",\"params\":[{\"key\":\"field\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Divide\",\"classify\":\"NUMBER\",\"description\":\"Divide\",\"example\":null,\"operation_func\":\"Divide\",\"params\":[{\"key\":\"by\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"JsonToString\",\"classify\":\"STRING\",\"description\":\"JsonToString\",\"example\":null,\"operation_func\":\"JsonToString\",\"params\":null},{\"name\":\"EnumMapping\",\"classify\":\"NORMAL\",\"description\":\"EnumMapping\",\"example\":null,\"operation_func\":\"EnumMapping\",\"params\":[{\"key\":\"mapping\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"TimeDiff\",\"classify\":\"DATE\",\"description\":\"TimeDiff\",\"example\":null,\"operation_func\":\"TimeDiff\",\"params\":[{\"key\":\"start_time\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"start_time_format\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"end_time\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"end_time_format\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"time_unit\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Regex\",\"classify\":\"NUMBER\",\"description\":\"Regex\",\"example\":null,\"operation_func\":\"Regex\",\"params\":[{\"key\":\"regex\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"DateToString\",\"classify\":\"DATE\",\"description\":\"DateToString\",\"example\":null,\"operation_func\":\"DateToString\",\"params\":[{\"key\":\"format\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Multiply\",\"classify\":\"NUMBER\",\"description\":\"Multiply\",\"example\":null,\"operation_func\":\"Multiply\",\"params\":[{\"key\":\"by\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"ReserveOrDefaultByTag\",\"classify\":\"NUMBER\",\"description\":\"ReserveOrDefaultByTag\",\"example\":null,\"operation_func\":\"ReserveOrDefaultByTag\",\"params\":[{\"key\":\"tag\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"special_tag\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"default_value\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"ListMapping\",\"classify\":\"NORMAL\",\"description\":\"ListMapping\",\"example\":null,\"operation_func\":\"ListMapping\",\"params\":[{\"key\":\"mapping\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Md5\",\"classify\":\"STRING\",\"description\":\"Md5\",\"example\":null,\"operation_func\":\"Md5\",\"params\":null},{\"name\":\"TimeStampToDate\",\"classify\":\"DATE\",\"description\":\"TimeStampToDate\",\"example\":null,\"operation_func\":\"TimeStampToDate\",\"params\":[{\"key\":\"unit\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":false}]},{\"name\":\"Replace\",\"classify\":\"STRING\",\"description\":\"Replace\",\"example\":null,\"operation_func\":\"Replace\",\"params\":[{\"key\":\"searchString\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"replacement\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":false}]},{\"name\":\"SubString\",\"classify\":\"STRING\",\"description\":null,\"example\":null,\"operation_func\":\"SubString\",\"params\":[{\"key\":\"begin\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"end\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"StringToDate\",\"classify\":\"DATE\",\"description\":\"StringToDate\",\"example\":null,\"operation_func\":\"StringToDate\",\"params\":[{\"key\":\"format\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"DataMask\",\"classify\":\"NORMAL\",\"description\":\"DataMask\",\"example\":null,\"operation_func\":\"DataMask\",\"params\":[{\"key\":\"mask_word\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true},{\"key\":\"mask_key_words\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"ParseJson\",\"classify\":\"STRING\",\"description\":\"ParseJson\",\"example\":null,\"operation_func\":\"ParseJson\",\"params\":null},{\"name\":\"Base64Operator\",\"classify\":\"STRING\",\"description\":\"Base64Operator\",\"example\":null,\"operation_func\":\"Base64Operator\",\"params\":[{\"key\":\"type\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Subtract\",\"classify\":\"NUMBER\",\"description\":\"Subtract\",\"example\":null,\"operation_func\":\"Subtract\",\"params\":[{\"key\":\"by\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"Split\",\"classify\":\"STRING\",\"description\":\"Split\",\"example\":null,\"operation_func\":\"Split\",\"params\":[{\"key\":\"by\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":true}]},{\"name\":\"UuidFromString\",\"classify\":\"STRING\",\"description\":\"UuidFromString\",\"example\":null,\"operation_func\":\"UuidFromString\",\"params\":null},{\"name\":\"ObjectToList\",\"classify\":\"STRING\",\"description\":\"ObjectToList\",\"example\":null,\"operation_func\":\"ObjectToList\",\"params\":null},{\"name\":\"GetOrDefault\",\"classify\":\"STRING\",\"description\":\"GetOrDefault\",\"example\":null,\"operation_func\":\"GetOrDefault\",\"params\":[{\"key\":\"default_value\",\"value\":null,\"description\":null,\"example\":null,\"mandatory\":false}]}]}",
  "message": ""
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
