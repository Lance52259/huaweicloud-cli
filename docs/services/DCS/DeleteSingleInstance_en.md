# DeleteSingleInstance

This API is used to delete a specified DCS instance to free up all resources occupied by it.

 > To delete pay-per-use resources, perform operations in this section. To unsubscribe from resources billed in yearly/monthly mode, see [Unsubscribing from Yearly/Monthly Resources] (https://support.huaweicloud.com/api-oce/zh-cn_topic_0082522030.html#section2).


- Service: DCS (DCS)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud DCS DeleteSingleInstance --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
