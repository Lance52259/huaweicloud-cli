# ListVersionDetails

This API is used to query versions of VPC Endpoint APIs.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud VPCEP ListVersionDetails --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].status
    string    Specifies the version status.● CURRENT: indicates a primary version.● SUPPORT: indicates an earlier version which is still supported.  ● DEPRECATED: indicates deprecated version which may be deleted later.
  versions.[N].id
    string    Specifies the API version ID.
  versions.[N].updated
    string    Specifies the time the API version was released. The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  versions.[N].version
    string    Specifies the supported version number.
  versions.[N].min_version
    string    Specifies the supported microversion number. If the APIs do not support microversions, the parameter is left blank.
  versions.[N].links.[N].href
    string    Specifies the reference address of the current API version.
  versions.[N].links.[N].type
    string    Specifies the MIME type of the request body. The value is application/json.
  versions.[N].links.[N].rel
    string    Specifies the relationship between the current API version and the referenced address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v1",
      "links": [
        {
          "href": "https://{vpcep_uri}/v1",
          "rel": "self",
          "type": "application/json"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-30T00:00:00Z",
      "version": "1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
