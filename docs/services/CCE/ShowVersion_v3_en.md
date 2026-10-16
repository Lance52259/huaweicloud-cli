# ShowVersion

This API is used to query the list of API versions supported by CCE.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCE ShowVersion/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  versions.[N].id
    string    **Definition**
    API version ID, for example, **v3**
    **Constraints**
    The value is fixed based on the server configurations and cannot be changed.
    **Range**
    - **v3**
    - **v3.1**
    
    **Default Value**
    N/A
  versions.[N].links.[N].href
    string    **Definition**
    API version link
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  versions.[N].links.[N].rel
    string    **Definition**
    Link attributes
    **Constraints**
    N/A
    **Range**
    - **self** indicates a self link, which contains the resource of the version link. It is used when immediate tracing is required.
    
    **Default Value**
    N/A
  versions.[N].min_version
    string    **Definition**
    Microversion. If the APIs of this version support microversions, set this parameter to the supported minimum microversion. If no microversion is supported, this parameter is an empty string.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  versions.[N].status
    string    **Definition**
    API version status
    **Constraints**
    N/A
    **Range**
    - **CURRENT**: This is the preferred API version.
    - **SUPPORTED**: This is an old API version that is still supported.
    - **DEPRECATED**: This is a deprecated version that will be deleted.
    
    **Default Value**
    N/A
  versions.[N].updated
    string    **Definition**
    Time when the API was released (UTC). For example, if the API version is v3, the value is **2018-09-15 00:00:00Z**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  versions.[N].version
    string    **Definition**
    Microversion. If the APIs of this version support microversions, set this parameter to the supported maximum microversion. If no microversion is supported, this parameter is an empty string.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "versions": [
    {
      "id": "v3",
      "links": [
        {
          "href": "https://cce.region.***.com/v3",
          "rel": "self"
        }
      ],
      "min_version": "",
      "status": "CURRENT",
      "updated": "2018-09-15 00:00:00Z",
      "version": ""
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
