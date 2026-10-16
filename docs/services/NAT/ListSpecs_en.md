# ListSpecs

This API is used to query the list of NAT gateway specifications supported by a project.

- Service: NAT (NAT)
- API Version: v2
- Request: `GET /v3/{{project_id}}/private-nat/specs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud NAT ListSpecs --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  specs.[N].name
    string    Specifies the specification name.
  specs.[N].code
    string    Specifies the specification code.
  specs.[N].cbc_code
    string    Specifies the specification code on Cloud Business Center (CBC).
  specs.[N].rule_max
    integer    Specifies the maximum number of rules.
  specs.[N].sess_max
    integer    Specifies the maximum number of connections.
  specs.[N].bps_max
    integer    Specifies the maximum bandwidth in bit/s.
  specs.[N].pps_max
    integer    Specifies the maximum PPS.
  specs.[N].qps_max
    integer    Specifies the maximum QPS.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "specs": [
    {
      "bps_max": 233,
      "cbc_code": "privatenat_small",
      "code": "1",
      "name": "Small",
      "pps_max": 20000,
      "qps_max": 6000,
      "rule_max": 20,
      "sess_max": 2000
    },
    {
      "bps_max": 584,
      "cbc_code": "privatenat_medium",
      "code": "2",
      "name": "Medium",
      "pps_max": 50000,
      "qps_max": 9000,
      "rule_max": 50,
      "sess_max": 5000
    },
    {
      "bps_max": 2336,
      "cbc_code": "privatenat_large",
      "code": "3",
      "name": "Large",
      "pps_max": 200000,
      "qps_max": 10000,
      "rule_max": 200,
      "sess_max": 20000
    },
    {
      "bps_max": 5840,
      "cbc_code": "privatenat_xlarge",
      "code": "4",
      "name": "Extra-large",
      "pps_max": 500000,
      "qps_max": 10000,
      "rule_max": 500,
      "sess_max": 50000
    },
    {
      "bps_max": 58400,
      "cbc_code": "privatenat_xxlarge",
      "code": "5",
      "name": "Extra-xlarge",
      "pps_max": 5000000,
      "qps_max": 100000,
      "rule_max": 5000,
      "sess_max": 500000
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
