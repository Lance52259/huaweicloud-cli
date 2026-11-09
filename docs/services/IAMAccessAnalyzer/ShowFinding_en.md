# ShowFinding

Retrieve information about the specified finding.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `GET /v5/analyzers/{{analyzer_id}}/findings/{{finding_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --finding_id
    required    string    path    Unique identifier of a finding
```

## Examples

```bash
hcloud IAMAccessAnalyzer ShowFinding --cli-profile=profileName --analyzer_id=value --finding_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  finding.action.[N]
    array<string>    Action that can be used by external principals
  finding.analyzed_at
    string    Time when a resource is analyzed
  finding.condition.[N].key
    string    Identifier or name of a condition key
  finding.condition.[N].value
    string    Value of the condition key
  finding.created_at
    string    Time when the findings were generated
  finding.finding_details.[N].external_access_details.action.[N]
    array<string>    Action that can be used by external principals
  finding.finding_details.[N].external_access_details.condition.[N].key
    string    Identifier or name of a condition key
  finding.finding_details.[N].external_access_details.condition.[N].value
    string    Value of the condition key
  finding.finding_details.[N].external_access_details.is_public
    boolean    Whether the policy that generates findings allows public access to resources
  finding.finding_details.[N].external_access_details.principal
    string    An external principal that accesses resources in a zone of trust.
  finding.finding_details.[N].external_access_details.principal.identifier
    string    Identifier of a principal.
  finding.finding_details.[N].external_access_details.principal.type
    string    Type of a principal.
    - **all_principal**: all principals
    - **account**
    - **all_user_in_account**: all users in an account
    - **all_agency_in_account**: all agencies in an account
    - **all_identity_provider_in_account**: all identity providers in an account
    - **specific_user**: specific user
    - **specific_agency**: specific agency
    - **specific_group**: specific user group
    - **specific_identity_provider**: specific identity provider
  finding.finding_details.[N].external_access_details.sources.[N]
    array<string>    Source of findings.
    - **bucket_acl**: bucket ACL
    - **bucket_policy**: bucket policy
  finding.finding_details.[N].privilege_escalation_details.actions.[N]
    array<string>    Specified set of operations to be analyzed.
  finding.finding_details.[N].privilege_escalation_details.resource
    string    Unique identifier of a resource
  finding.finding_details.[N].privilege_escalation_details.principal
    string    Principal that accesses resources in a zone of trust.
  finding.finding_details.[N].privilege_escalation_details.principal.identifier
    string    Identifier of a principal.
  finding.finding_details.[N].privilege_escalation_details.principal.type
    string    Type of a principal.
    - **all_principal**: all principals
    - **account**
    - **all_user_in_account**: all users in an account
    - **all_agency_in_account**: all agencies in an account
    - **all_identity_provider_in_account**: all identity providers in an account
    - **specific_user**: specific user
    - **specific_agency**: specific agency
    - **specific_group**: specific user group
    - **specific_identity_provider**: specific identity provider
  finding.finding_details.[N].privilege_escalation_details.active_action
    string    Operations that can be triggered through privilege escalation access paths.
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal
    string    Principal that accesses resources in a zone of trust.
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal.identifier
    string    Identifier of a principal.
  finding.finding_details.[N].privilege_escalation_details.path.[N].principal.type
    string    Type of a principal.
    - **all_principal**: all principals
    - **account**
    - **all_user_in_account**: all users in an account
    - **all_agency_in_account**: all agencies in an account
    - **all_identity_provider_in_account**: all identity providers in an account
    - **specific_user**: specific user
    - **specific_agency**: specific agency
    - **specific_group**: specific user group
    - **specific_identity_provider**: specific identity provider
  finding.finding_details.[N].privilege_escalation_details.path.[N].resources.[N]
    array<string>    Unique identifier of a resource
  finding.finding_details.[N].privilege_escalation_details.path.[N].action
    string    Operations involved in this step.
  finding.finding_details.[N].unused_iam_user_access_key_details.access_key_id
    string    Unique ID of a user access key
  finding.finding_details.[N].unused_iam_user_access_key_details.last_accessed
    string    Last access time of a user access key.
  finding.finding_details.[N].unused_iam_user_password_details.last_accessed
    string    Last access time of a user password
  finding.finding_details.[N].unused_permission_details.service
    string    Name of the cloud service corresponding to the permission
  finding.finding_details.[N].unused_permission_details.last_accessed
    string    Last access time of the cloud service.
  finding.finding_details.[N].unused_permission_details.actions.[N].action
    string    Authorization item name.
  finding.finding_details.[N].unused_permission_details.actions.[N].last_accessed
    string    Last access time of the authorization item.
  finding.finding_details.[N].unused_permission_details.actions.[N].role_sources.[N]
    array<string>    List of role sources accessed through this operation.
  finding.finding_details.[N].unused_permission_details.actions.[N].identity_policy_sources.[N]
    array<string>    List of identity policy sources accessed through this operation.
  finding.finding_details.[N].unused_iam_agency_details.last_accessed
    string    Last access time of the agency.
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.access_key_id
    string    Unique ID of a user access key.
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.last_accessed
    string    Last access time of a user access key.
  finding.finding_details.[N].iam_bp_root_user_has_access_key_details.created_at
    string    Time when the user access key is created.
  finding.finding_details.[N].iam_bp_access_api_with_password_details.user_id
    string    Unique ID of the user.
  finding.finding_details.[N].iam_bp_access_api_with_password_details.last_access_api_with_pwd_at
    string    Last time when a user accessed APIs with a password.
  finding.finding_details.[N].iam_bp_access_api_with_password_details.user_created_at
    string    Time when the user was created.
  finding.finding_details.[N].iam_bp_login_protection_disabled_details.user_id
    string    Unique ID of the user.
  finding.finding_details.[N].iam_bp_login_protection_disabled_details.user_created_at
    string    Time when the user was created.
  finding.finding_details.[N].iam_bp_mfa_unconfigured_details.user_id
    string    Unique ID of the user.
  finding.finding_details.[N].iam_bp_mfa_unconfigured_details.user_created_at
    string    Time when the user was created.
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_user_details.user_id
    string    Unique ID of the user.
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_user_details.permission_name
    string    Permission name.
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_user_details.user_id
    string    Unique ID of the user.
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_user_details.policy_name
    string    Policy name.
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_agency_details.agency_id
    string    Unique ID of the agency.
  finding.finding_details.[N].iam_bp_assign_high_risk_sys_policy_or_role_to_agency_details.permission_name
    string    Permission name.
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_agency_details.agency_id
    string    Unique ID of the agency.
  finding.finding_details.[N].iam_bp_attach_high_risk_sys_identity_policy_to_agency_details.policy_name
    string    Policy name.
  finding.finding_type
    string    Finding type.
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
  finding.id
    string    Unique identifier of a finding
  finding.is_public
    boolean    Whether the policy that generates findings allows public access to resources
  finding.principal
    string    An external principal that accesses resources in a zone of trust.
  finding.principal.identifier
    string    Identifier of a principal.
  finding.principal.type
    string    Type of a principal.
    - **all_principal**: all principals
    - **account**
    - **all_user_in_account**: all users in an account
    - **all_agency_in_account**: all agencies in an account
    - **all_identity_provider_in_account**: all identity providers in an account
    - **specific_user**: specific user
    - **specific_agency**: specific agency
    - **specific_group**: specific user group
    - **specific_identity_provider**: specific identity provider
  finding.resource
    string    Unique identifier of a resource
  finding.resource_id
    string    Unique identifier of a resource
  finding.resource_owner_account
    string    ID of the account that owns resources
  finding.resource_project_id
    string    Identifier of the project that the resource belongs to
  finding.resource_type
    string    Resource type.
    - **iam:agency**: IAM agency
    - **iam:user**: IAM user
    - **kms:cmk**: DEW shared key
    - **obs:bucket**: OBS bucket
    - **swr:repo**: SWR image repository
    - **cbr:backup**: CBR backup
    - **ims:image**: IMS image
  finding.sources.[N]
    array<string>    Source of findings.
    - **bucket_acl**: bucket ACL
    - **bucket_policy**: bucket policy
  finding.status
    string    Finding status.
    - **active**
    - **archived**
    - **resolved**
  finding.updated_at
    string    Time when the findings were updated
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "finding": {
    "action": [
      "obs:bucket:listBucket"
    ],
    "analyzed_at": "2023-09-07T08:04:41.698Z",
    "condition": [
      {
        "key": "g:PrincipalOrgId",
        "value": "org_id"
      }
    ],
    "created_at": "2023-09-07T08:04:41.698Z",
    "id": "{finding_id}",
    "is_public": false,
    "principal": {
      "identifier": "{domain_id}",
      "type": "account"
    },
    "resource": "obs:{region_id}::bucket:{bucket_name}",
    "resource_owner_account": "{domain_id}",
    "resource_type": "obs:bucket",
    "sources": [
      "bucket_policy"
    ],
    "status": "active",
    "updated_at": "2023-09-07T08:04:41.698Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
