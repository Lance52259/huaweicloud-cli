# UpdateEpsAccount

Associating an Enterprise Project with a HUAWEI CLOUD Stack Account.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}"
"https://ip:port/rest/vdc/v3.2/federation-hcs/enterprise-projects"
```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.2/federation-hcs/enterprise-projects`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --accounts.[N].account_id
    required    string    body    account id。
  --accounts.[N].action
    required    string    body    Operation on the current account. The value is set to "add" during binding and "delete" during unbinding.
  --eps_id
    required    string    body    Enterprise project id.
  --accounts.[N].delete_remote
    optional    boolean    body    Indicates whether to be delete remote enterprise project when canceling the Cloud Federation setting.
  --accounts.[N].federation_eps_id
    optional    string    body    The associated Huawei Cloud Stack enterprise project ID; if it is a newly created enterprise project, this field will be empty.
  --accounts.[N].federation_eps_name
    optional    string    body    The associated Huawei Cloud Stack enterprise project name will be created in Huawei Cloud Stack if federation_eps_id is empty.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateEpsAccount --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accounts": [
      {
        "account_id": "value",
        "action": "value",
        "delete_remote": true,
        "federation_eps_id": "value",
        "federation_eps_name": "value"
      }
    ],
    "eps_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateEpsAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "taskId"
}
```

## Common Error Codes

No built-in error code data for this service.
