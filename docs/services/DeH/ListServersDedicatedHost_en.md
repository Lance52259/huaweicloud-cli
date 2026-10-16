# ListServersDedicatedHost

This API is used to query information about deployed ECSs on a DeH.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/dedicated-hosts/{{dedicated_host_id}}/servers`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dedicated_host_id
    required    string    path    -
  --limit
    optional    integer    query    -
  --marker
    optional    string    query    -
```

## Examples

```bash
hcloud DeH ListServersDedicatedHost --cli-profile=profileName --project_id=value --dedicated_host_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].addresses.{*}.[N].addr
    string    -
  servers.[N].addresses.{*}.[N].version
    integer    -
  servers.[N].addresses.{*}.[N].OS-EXT-IPS:type
    string    -
  servers.[N].addresses.{*}.[N].OS-EXT-IPS-MAC:mac_addr
    string    -
  servers.[N].created
    string    -
  servers.[N].flavor.id
    string    -
  servers.[N].id
    string    -
  servers.[N].name
    string    -
  servers.[N].status
    string    -
  servers.[N].tenant_id
    string    -
  servers.[N].updated
    string    -
  servers.[N].user_id
    string    -
  servers.[N].task_state
    string    -
  servers.[N].image.id
    string    -
  servers.[N].metadata.os_type
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "addresses": {
        "68269e6e-4a27-441b-8029-35373ad50bd9": [
          {
            "addr": "192.168.0.3",
            "version": 4
          }
        ]
      },
      "created": "2012-09-07T16:56:37Z",
      "flavor": {
        "id": "1"
      },
      "id": "05184ba3-00ba-4fbc-b7a2-03b62b884931",
      "image": {
        "id": "1ce5800a-e487-4c1b-b264-3353a39e2b4b"
      },
      "metadata": {
        "os_type": "Linux"
      },
      "name": "new-server-test",
      "status": "ACTIVE",
      "task_state": "",
      "tenant_id": "openstack",
      "updated": "2012-09-07T16:56:37Z",
      "user_id": "fake"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
