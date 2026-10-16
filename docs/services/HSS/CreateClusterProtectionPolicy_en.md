# CreateClusterProtectionPolicy

This API is used to create a cluster protection policy.

- Service: HSS (HSS)
- API Version: v5
- Request: `POST /v5/{{project_id}}/cluster-protect/policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --content.action
    required    integer    body    Protective Actions
      - 0: report an alarm
      - 1: block
      - 2: allow
  --content.enable_image_startup
    required    boolean    body    Whether to allow the startup of unscanned images
  --content.policy_type
    required    string    body    Alarm policy type. It can be:
    - vuls: vulnerability
    - baselines: baseline
    - malwares: malicious script
  --content.risky_item.[N]
    required    array<string>    body    Risky item ID
  --content.severity
    required    integer    body    Risk Severity
  --parameters
    required    string    body    Policy Parameter Value
  --policy_description
    required    string    body    Description
  --policy_id
    required    string    body    Policy ID
  --policy_name
    required    string    body    Policy Name
  --resources.[N].cluster_id
    required    string    body    Cluster ID
  --resources.[N].cluster_name
    required    string    body    Cluster Name
  --resources.[N].images.[N]
    required    array<string>    body    Image name
  --resources.[N].labels.[N]
    required    array<string>    body    label
  --resources.[N].namespaces.[N]
    required    array<string>    body    namespace
  --template_id
    required    string    body    Template ID
  --white_image_list.[N].cluster_id
    required    string    body    **Definition**
    Cluster ID.
    **Range**
    N/A
  --white_image_list.[N].image_name
    required    string    body    **Definition**
    Image name.
    **Range**
    N/A
  --white_image_list.[N].image_version
    required    string    body    **Definition**
    Image tag.
    **Range**
    N/A
```

## Examples

1. Run `hcloud HSS CreateClusterProtectionPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS CreateClusterProtectionPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "content": {
      "action": 1,
      "enable_image_startup": true,
      "policy_type": "value",
      "risky_item": [
        {}
      ],
      "severity": 1
    },
    "parameters": "value",
    "policy_description": "value",
    "policy_id": "value",
    "policy_name": "value",
    "resources": [
      {
        "cluster_id": "value",
        "cluster_name": "value",
        "images": [
          {}
        ],
        "labels": [
          {}
        ],
        "namespaces": [
          {}
        ]
      }
    ],
    "template_id": "value",
    "white_image_list": [
      {
        "cluster_id": "value",
        "image_name": "value",
        "image_version": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS CreateClusterProtectionPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
