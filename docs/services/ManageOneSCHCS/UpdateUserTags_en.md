# UpdateUserTags

Modify user tags. 

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.0/users/{user_id}/tags
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.0/users/{{user_id}}/tags`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. The value is a string of 1 to 36 characters.
  --add_tags.[N].key
    optional    string    body    tag key
  --add_tags.[N].value
    optional    string    body    tag value
  --delete_tags.[N].key
    optional    string    body    tag key
  --delete_tags.[N].value
    optional    string    body    tag value
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateUserTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateUserTags --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "add_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "delete_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "user_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateUserTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
