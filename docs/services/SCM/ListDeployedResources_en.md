# ListDeployedResources

Query the resources deployed for the issued and uploaded non-SM series cryptographic algorithm certificates.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/deployed-resources`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --certificate_ids.[N]
    required    array<string>    body    Certificate ID list.
  --service_names.[N]
    required    array<string>    body    Service name list.
    - WAF: Query WAF resources associated with a certificate.
    - CDN: Query the CDN resources associated with a certificate.
    - ELB: Query the resources associated with ELB (classic) of a certificate.
    - ALL: Query the resources of the preceding four services.
```

## Examples

1. Run `hcloud SCM ListDeployedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ListDeployedResources --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "certificate_ids": [
      {}
    ],
    "service_names": [
      {}
    ]
  }
}
```

```bash
hcloud SCM ListDeployedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  results.[N].certificate_id
    string    Certificate ID.
  results.[N].total_num
    integer    Number of resources deployed for the certificate in the current service.
  results.[N].deployed_resources.[N].service
    string    Name of the resource service where the certificate has been deployed.
    - WAF: The certificate is associated with WAF resources.
    - CDN: The certificate is associated with the resources of the content delivery network.
    - ELB: The certificate is associated with ELB (classic) resources.
  results.[N].deployed_resources.[N].resource_num
    integer    Number of resources deployed for the certificate in the current service.
  results.[N].deployed_resources.[N].resource_location
    string    Global service or region-level service.
  results.[N].deployed_resources.[N].region_resources.[N].region_id
    string    Region ID. If the service is a global service, set **region_id** to **global**. Other services are named based on the IAM.
  results.[N].deployed_resources.[N].region_resources.[N].is_error
    boolean    Indicates whether an exception occurs in the response when the resource information of the current region is requested.
    - true: An exception occurs. The statistics of the current region are inaccurate.
    - false: No exception occurs. The statistics of the current region are correct.
  results.[N].deployed_resources.[N].region_resources.[N].resources.[N].resource_id
    string    Resource ID.
  results.[N].deployed_resources.[N].region_resources.[N].resources.[N].resource_name
    string    Resource name. Options:
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "results": [
    {
      "certificate_id": "scs1665472591541",
      "deployed_resources": [
        {
          "region_resources": [
            {
              "is_error": false,
              "region_id": "cn-north-7",
              "resources": [
                {
                  "resource_id": "d93c9fe40959468eb2baf32590a1140a",
                  "resource_name": "xxxx"
                }
              ]
            }
          ],
          "resource_location": "region",
          "resource_num": 1,
          "service": "ELB"
        }
      ],
      "total_num": 1
    }
  ]
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SCM.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
