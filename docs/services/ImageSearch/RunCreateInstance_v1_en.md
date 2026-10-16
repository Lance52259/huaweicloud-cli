# RunCreateInstance

This API is used to create an instance. An image library is created in the instance to store image features.

- Service: ImageSearch (ImageSearch)
- API Version: v1
- Request: `POST /v1/{{project_id}}/service`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --model
    required    string    body    Model name. The following model names are supported:
    - **common-search**: searches for images of similar content or categories in the image library.
    - **image-recommend**: searches for and recommends the same or similar copyrighted images in the copyrighted photographic image library.
    - **image-copyright**: quickly recognizes infringed images from the large image library.
  --name
    required    string    body    Instance name.
    - The value can contain only lowercase letters, digits, hyphens (-), and underscores (_).
    - The value starts with a letter and contains up to 16 characters.
  --description
    optional    string    body    Description
  --level
    optional    integer    body    Specifications, that is, the image quantity in an instance. The default value is **30000000**. Currently, only the default specifications are supported.
  --tags.[N]
    optional    array<string>    body    Custom image tag. Each instance supports a maximum of 10 tags. Uppercase letters are not supported.
```

## Examples

1. Run `hcloud ImageSearch RunCreateInstance/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ImageSearch RunCreateInstance/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "level": 1,
    "model": "value",
    "name": "value",
    "tags": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ImageSearch RunCreateInstance/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  domain
    string    Model name or domain name.
  desc
    string    Description
  registerDate
    integer    Registration time.
  expiredDate
    integer    Expiration time. **-1** indicates that an instance will never expire.
  level
    integer    Specifications, that is, the image quantity in an instance. The default value is **30000000**.
  tags.[N]
    array<string>    Custom image tag.
  status
    string    Instance status. The options are as follows:  - **NORMAL** - **ARREARAGE** - **CREATION** - **CREATION_FAILD** - **DELETING** - **DELETING_FAILED** - **ABNORMAL**
  instanceName
    string    Instance name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desc": "register service for user model test.",
  "domain": "model description",
  "expiredDate": -1,
  "instanceName": "test_instance ",
  "level": 30000000,
  "registerDate": 1528203334203,
  "status": "NORMAL",
  "tags": [
    "tag1",
    "tag2"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IS.3000",
  "error_msg": "TInstance name is already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
