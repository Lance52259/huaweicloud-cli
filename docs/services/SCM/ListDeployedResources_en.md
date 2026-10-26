# ListDeployedResources

Query the resources deployed for the issued and uploaded non-SM series cryptographic algorithm certificates.

- Service: SCM (SCM)
- API Version: v3
- Request: `POST /v3/scm/deployed-resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SCM ListDeployedResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SCM ListDeployedResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SCM ListDeployedResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
