# CommitContract

Submit the contract

- Service: EDS (EDS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
  --approver_id
    optional    string    body    Approver id
  --approver_name
    optional    string    body    Approver name
  --contract_description
    optional    string    body    Contract description.
  --contract_name
    optional    string    body    Contract name
  --offer_id
    optional    string    body    offer ID
  --offer_name
    optional    string    body    offer name
  --owner_connector_id
    optional    string    body    Provider connector id.
  --owner_connector_name
    optional    string    body    Provider connector name
  --subscribe_connector_id
    optional    string    body    Subscription connector id
  --subscribe_connector_name
    optional    string    body    Subscription connector name
  --subscriber_id
    optional    string    body    Subscriber id.
  --subscriber_name
    optional    string    body    Subscriber name.
  --use_control_policies.[N].action
    optional    string    body    Restricted operation
  --use_control_policies.[N].additional_attributes.{*}
    optional    string    body    Extended attribute of a policy.
  --use_control_policies.[N].application.[N]
    optional    array<string>    body    Restricted applications list
  --use_control_policies.[N].how_many
    optional    integer    body    Limit the number of usage times.
  --use_control_policies.[N].when
    optional    object    body    Restricted use time
  --use_control_policies.[N].where.[N]
    optional    array<string>    body    List of restricted locations
  --use_control_policies.[N].who.[N]
    optional    array<string>    body    Restricted user list
```

## Examples

1. Run `hcloud EDS CommitContract --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EDS CommitContract --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "approver_id": "value",
    "approver_name": "value",
    "contract_description": "value",
    "contract_name": "value",
    "offer_id": "value",
    "offer_name": "value",
    "owner_connector_id": "value",
    "owner_connector_name": "value",
    "subscribe_connector_id": "value",
    "subscribe_connector_name": "value",
    "subscriber_id": "value",
    "subscriber_name": "value",
    "use_control_policies": [
      {
        "action": "value",
        "additional_attributes": {
          "{*}": "value"
        },
        "application": [
          {}
        ],
        "how_many": 1,
        "when": "value",
        "where": [
          {}
        ],
        "who": [
          {}
        ]
      }
    ]
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EDS CommitContract --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  contract_id
    string    Contract id
  contract_name
    string    Contract name
  result_code
    string    Contract operation result code
  result_description
    string    Contract operation result description
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "contract_id": "string",
  "contract_name": "string",
  "result_code": "string",
  "result_description": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
