# ListStructTemplate

This interface is used to query structured templates.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v3/{{project_id}}/lts/struct/customtemplate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    optional    string    query    ID of the template to be queried. This parameter is optional. If this parameter is not transferred, all user-defined structured templates under the project are returned.
```

## Examples

```bash
hcloud LTS ListStructTemplate --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "create_time": 1641258099551,
      "demo_fields": [
        {
          "content": "2022-01-03/14:52:28",
          "field_name": "field1",
          "index": 0,
          "is_analysis": true,
          "type": "string"
        },
        {
          "content": "this",
          "field_name": "field2",
          "index": 1,
          "is_analysis": true,
          "type": "string"
        },
        {
          "content": "log",
          "field_name": "field3",
          "index": 2,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "is",
          "field_name": "field4",
          "index": 3,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "Error",
          "field_name": "field5",
          "index": 4,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "NO",
          "field_name": "field6",
          "index": 5,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "13 Test",
          "field_name": "field7",
          "index": 6,
          "is_analysis": false,
          "type": "string"
        },
        {
          "content": "286",
          "field_name": "field8",
          "index": 7,
          "is_analysis": false,
          "type": "long"
        }
      ],
      "demo_label": "{}",
      "demo_log": "2022-01-03/14:52:28 this log is Error NO 13 test 286",
      "id": "43a8cc7b-b632-4c36-a65d-8150e98219f1",
      "project_id": "2a473356cca5487f8373be89xxxxxxxx",
      "rule": {
        "param": "{\"keyObject\":{\"0\":\"field1\",\"1\":\"field2\",\"2\":\"field3\",\"3\":\"field4\",\"4\":\"field5\",\"5\":\"field6\",\"6\":\"field7\",\"7\":\"field8\"},\"tokenizer\":\" \"}",
        "type": "split"
      },
      "tag_fields": [
        {
          "content": "172.16.10.69",
          "field_name": "hostIP",
          "index": 0,
          "is_analysis": true,
          "type": "string"
        }
      ],
      "template_name": "testSplit13",
      "template_type": "split"
    }
  ]
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2017",
  "error_msg": "Find struct template failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
