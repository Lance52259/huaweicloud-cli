# ShowMemberGroupAndStream

This command can be invoked only by the administrator or delegated administrator to obtain the log streams of the organization member log group.

- Service: LTS (LTS)
- API Version: v2
- Request: `GET /v1/{{project_id}}/lts/{{member_account_id}}/all-streams`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --member_account_id
    required    string    path    Member account ID.
```

## Examples

```bash
hcloud LTS ShowMemberGroupAndStream --cli-profile=profileName --project_id=value --member_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results
    array    -
  results.log_group_id
    string    -
  results.log_group_name
    string    -
  results.log_streams
    array    -
  results.log_streams.log_stream_id
    string    -
  results.log_streams.log_stream_name
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "log_group_id": "dc4367b1-687e-42e3-81be-a0f882aa35bf",
      "log_group_name": "lts-group-kw2p",
      "log_streams": [
        {
          "log_stream_id": "bbc3e4e5-c289-42c6-a373-18a2dd95adbe",
          "log_stream_name": "lts-topic-lcbz"
        }
      ]
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
