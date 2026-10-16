# ShowOffer

Query details about a specified offer.

- Service: EDS (EDS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/offers/{{offer_id}}`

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
  --offer_id
    required    string    path    Contract id, which is the ID of the contract to be queried.
```

## Examples

```bash
hcloud EDS ShowOffer --cli-profile=profileName --project_id=value --connector_id=value --instance_id=value --offer_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  offer_id
    string    Contract id
  offer_name
    string    Contract name
  offer_resources.[N].resource_id
    string    Resource id
  offer_resources.[N].resource_title
    string    Resource name
  offer_resources.[N].resource_type
    string    File type of the resource
  offer_resources.[N].resource_category
    string    Resource classification
  offer_resources.[N].use_control_policies_template.[N].action
    string    Restricted operation
  offer_resources.[N].use_control_policies_template.[N].when
    object    Restricted use time
  offer_resources.[N].use_control_policies_template.[N].how_many
    integer    Limit the number of usage times.
  offer_resources.[N].use_control_policies_template.[N].where.[N]
    array<string>    List of restricted locations
  offer_resources.[N].use_control_policies_template.[N].who.[N]
    array<string>    Restricted user list
  offer_resources.[N].use_control_policies_template.[N].application.[N]
    array<string>    Restricted applications list
  offer_resources.[N].use_control_policies_template.[N].additional_attributes.{*}
    string    Extended attribute of a policy.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "offer_id": "string",
  "offer_name": "string",
  "offer_resources": [
    {
      "resource_category": "FILE",
      "resource_id": "string",
      "resource_title": "string",
      "resource_type": "string",
      "use_control_policies_template": [
        {
          "action": "VIEW",
          "additional_attributes": {
            "{*}": "string"
          },
          "application": [
            "string"
          ],
          "how_many": 0,
          "when": {},
          "where": [
            "string"
          ],
          "who": [
            "string"
          ]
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
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
