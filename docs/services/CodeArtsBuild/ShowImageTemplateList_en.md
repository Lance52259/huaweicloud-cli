# ShowImageTemplateList

Obtaining Image Templates

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/image/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CodeArtsBuild ShowImageTemplateList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result.image_templates.[N].image_id
    string    Image template ID.
  result.image_templates.[N].organization
    string    SWR image organization.
  result.image_templates.[N].image_name
    string    Image name.
  result.image_templates.[N].image_label
    string    Image label.
  result.image_templates.[N].base_image
    string    OS.
  result.image_templates.[N].title
    string    Image title.
  result.image_templates.[N].description
    string    Image description.
  result.image_templates.[N].create_time
    string    Image creation date.
  error
    string    Returned error message.
  status
    string    Returned status information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": "error_message",
  "result": {
    "image_templates": [
      {
        "base_image": "centos",
        "create_time": "2021-08-17T00:00:00Z",
        "description": "This base image is based on CentOS 7 and is used for ARM builds. It has the following tools installed: OpenJDK 1.8.0_40, Maven 3.5.3, Ant 1.10.3, Git, Wget, zip, unzip, bzip2, GCC, Make, and CMake.",
        "image_id": "e1579739-cd2e-11e9-b7c2-286ed489051f",
        "image_label": "arm-centos7-base-1.0.1",
        "image_name": "special_base_image",
        "organization": "codeci",
        "title": "CentOS 7-based arm Base Image"
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
