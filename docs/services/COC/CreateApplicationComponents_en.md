# CreateApplicationComponents

Create Component.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/components`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --application_id
    required    string    body    Application ID.
  --name
    required    string    body    Name.
```

## Examples

```bash
hcloud COC CreateApplicationComponents --cli-profile=profileName --application_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    UUID assigned by CMDB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n    \"data\": {\n        \"id\": \"68515189375e567c030ae770\",\n        \"name\": \"test44555\",\n        \"code\": null,\n        \"domainId\": \"dc2d76541f754d68a4c8d150262d92c2\",\n        \"applicationId\": \"683ec2a2e9b6551d8d14f0eb\",\n        \"path\": \"6826b1ea5e46017e7b4998dd.6826b1ea5e46017e7b4998de.683ec2a2e9b6551d8d14f0eb.68515189375e567c030ae770\",\n        \"createTime\": \"2025-06-17T11:29:13.549+00:00\",\n        \"updateTime\": \"2025-06-17T11:29:13.549+00:00\"\n    }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
