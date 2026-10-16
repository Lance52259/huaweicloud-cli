# ShowIssuesWrokFlowConfig

Querying the Work Item Transfer Configuration of a Scrum Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/workflow/config`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --tracker_id
    required    integer    query    Work item type ID [2,3,4,5,6,7]
```

## Examples

```bash
hcloud ProjectMan ShowIssuesWrokFlowConfig --cli-profile=profileName --project_id=value --tracker_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  workflows.[N].id
    string    UUID of the transferred data.
  workflows.[N].name
    string    Event Name
  workflows.[N].status_id
    integer    Status ID.
  workflows.[N].direct_to.[N].id
    string    UUID of the transferred data.
  workflows.[N].direct_to.[N].status_id
    integer    Status ID.
  workflows.[N].direct_to.[N].name
    string    Status
  workflows.[N].direct_to.[N].enabled
    boolean    Indicates whether to enable flow transfer.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "workflows": [
    {
      "direct_to": [
        {
          "enabled": true,
          "id": "2e645dbab6874a3eafa77ef06b97ea75",
          "name": "Adding entities or relationships",
          "status_id": 2
        }
      ],
      "id": "2e645dbab6874a3eafa77ef06b97ea75",
      "name": "Adding entities or relationships",
      "status_id": 1
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
