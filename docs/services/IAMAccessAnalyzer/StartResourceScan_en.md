# StartResourceScan

Start a scan of the policies applied to the specified resource immediately.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/scan`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --resource_owner_account
    required    string    body    ID of the account that owns resources
  --resource_urn
    required    string    body    Unique identifier of a resource
  --finding_type
    optional    string    body    Finding type.
    - **external_access**: external access
    - **privilege_escalation**: privilege escalation
    - **unused_iam_user_access_key**: unused access key
    - **unused_iam_user_password**: unused password
    - **unused_permission**: unused permission
    - **unused_iam_agency**: unused agency
    - **iam_bp_root_user_has_access_key**: an AK/SK pair is bound to the root user
    - **iam_bp_access_api_with_password**: APIs access using passwords
    - **iam_bp_login_protection_disabled**: login protection disabled
    - **iam_bp_mfa_unconfigured**: MFA not added
    - **iam_bp_assign_high_risk_sys_policy_or_role_to_user**: high-risk system-defined policies or roles attached to users
    - **iam_bp_attach_high_risk_sys_identity_policy_to_user**: high-risk system-defined identity policies attached to users
    - **iam_bp_assign_high_risk_sys_policy_or_role_to_agency**: high-risk system-defined policies or roles attached to agencies
    - **iam_bp_attach_high_risk_sys_identity_policy_to_agency**: high-risk system-defined identity policies attached to agencies
  --resource_id
    optional    string    body    Unique identifier of a resource
  --resource_project_id
    optional    string    body    Identifier of the project that the resource belongs to
```

## Examples

1. Run `hcloud IAMAccessAnalyzer StartResourceScan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer StartResourceScan --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "finding_type": "value",
    "resource_id": "value",
    "resource_owner_account": "value",
    "resource_project_id": "value",
    "resource_urn": "value"
  },
  "path": {
    "analyzer_id": "value"
  }
}
```

```bash
hcloud IAMAccessAnalyzer StartResourceScan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
