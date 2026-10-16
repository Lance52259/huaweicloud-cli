# ListQueryAllSearchCriterias

Queries all quick queries in a log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1.0/{{project_id}}/lts/groups/{{group_id}}/search-criterias`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies the group ID of the log group to which the log stream to be queried belongs. Generally, the value is a string of 36 characters.
    
    Default value: None
    
    Minimum length: 36
    
    Maximum length: 36
```

## Examples

```bash
hcloud LTS ListQueryAllSearchCriterias --cli-profile=profileName --project_id=value --group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "search_criterias": [
    {
      "criterias": [],
      "log_stream_id": "c0e668bd-32eb-428d-8d9b-8ff9e17b054e",
      "log_stream_name": "lts-topic-lqd interface CS"
    },
    {
      "criterias": [],
      "log_stream_id": "e142ef8e-0702-4a6f-abb0-172e0eaf8f36",
      "log_stream_name": "lts-urltwo URL"
    },
    {
      "criterias": [],
      "log_stream_id": "99e2b128-1771-4678-83c0-0d14410ffcf1",
      "log_stream_name": "lts-lts01-Entrusted Access"
    },
    {
      "criterias": [],
      "log_stream_id": "d2a3ed40-8dba-4538-9522-6e6455101787",
      "log_stream_name": "lts-split-Scheduled SQL Test"
    },
    {
      "criterias": [],
      "log_stream_id": "774cee72-fc25-4e2d-a2f2-d0379c8605a4",
      "log_stream_name": "lts-topic-lqdSQLtest"
    },
    {
      "criterias": [],
      "log_stream_id": "2413e15a-1fa9-47a6-ac50-8be75ca569e6",
      "log_stream_name": "lts-topic-lqd600"
    },
    {
      "criterias": [],
      "log_stream_id": "6595c251-18ef-4f97-a5c4-29877eaf8dc3",
      "log_stream_name": "lts-topic-JSON format"
    },
    {
      "criterias": [],
      "log_stream_id": "eaeb0d3d-89bb-47e4-b6b6-e01bd41af2e0",
      "log_stream_name": "lts-TEST-A3"
    },
    {
      "criterias": [],
      "log_stream_id": "1bc454cd-e352-4939-a7a5-f515eee0af85",
      "log_stream_name": "lts-duo-numberone"
    },
    {
      "criterias": [],
      "log_stream_id": "2b899d46-218c-4f0c-8ace-a36a290a83a0",
      "log_stream_name": "lts-test64 structuring"
    },
    {
      "criterias": [],
      "log_stream_id": "6b78cb81-9199-4463-8445-611dbd088e72",
      "log_stream_name": "lts-urlip port"
    },
    {
      "criterias": [
        {
          "criteria": "content : this",
          "id": "6be3877c-66d0-4189-b05c-25704a3213b7",
          "name": "testCreate",
          "search_type": "ORIGINALLOG"
        }
      ],
      "log_stream_id": "f3d853be-0576-4dff-aee9-c093e4924b63",
      "log_stream_name": "lts-topic-lqdjiegou"
    },
    {
      "criterias": [],
      "log_stream_id": "60906859-e91e-4d4a-9a21-ae319f544567",
      "log_stream_name": "lts-lqd-Nginxshili"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "message": {
    "code": "LTS.0201",
    "details": "The log group does not existed"
  }
}
```
### Error response example (HTTP 500)

```json
{
  "message": {
    "code": "LTS.0203",
    "details": "Internal Server Error"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
