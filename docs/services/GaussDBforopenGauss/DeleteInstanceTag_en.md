# DeleteInstanceTag

This API is used to delete tags of a DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `DELETE /v3/{{project_id}}/instances/{{instance_id}}/tag`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_id
    required    string    path    **Definition**:
    Instance ID, this parameter is the unique identifier for the instance created by the user.
    **Constraints**:
    N/A
    **Range**:
    Can only consist of English letters and numbers, with a length of 36 characters.
    **Default Value**:
    N/A
  --key
    required    string    query    **Definition**:
    Tag key. You can obtain a tag key by referring to [Querying Tags of a Specific Instance](#EN-US_TOPIC_0000002014026385).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud GaussDBforopenGauss DeleteInstanceTag --cli-profile=profileName --project_id=value --instance_id=value --key=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    **Definition**:
    Processing results.
    **Constraints**:
    N/A
    **Range**:
    succeed: The instance tags are deleted successfully.
    **Default Value**:
    N/A
  instance_id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instance_name
    string    **Definition**:
    Instance name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "8475b0ed1ca149f2887952a27fda1739in14",
  "instance_name": "gaussdb-01",
  "result": "succeed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
