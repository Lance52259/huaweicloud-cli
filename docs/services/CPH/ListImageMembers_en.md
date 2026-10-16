# ListImageMembers

This API is used to obtain projects that the image is shared with.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/images/{{image_id}}/members`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    path    Specifies the image ID.
```

## Examples

```bash
hcloud CPH ListImageMembers --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  members.[N].create_time
    integer    Specifies the time when the image was shared.
  members.[N].update_time
    integer    Specifies the update time.
  members.[N].image_id
    string    Specifies the image ID.
  members.[N].member_id
    string    Specifies the IDs of the projects that the image is shared with.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "create_time": 1713320018058,
      "image_id": "23030320230421e300221a2000004167",
      "member_id": "87dc6af96095488d9205b6f31f314b16",
      "update_time": 1713320018058
    },
    {
      "create_time": 1713083265307,
      "image_id": "23030320230421e300221a2000004167",
      "member_id": "6733a7ad58694af18c7ee4820052d63f",
      "update_time": 1713083265307
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
