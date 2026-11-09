# ListAccessPreviewFindings

Retrieve a list of findings for the specified preview access.

- Service: IAMAccessAnalyzer (IAMAccessAnalyzer)
- API Version: v1
- Request: `POST /v5/analyzers/{{analyzer_id}}/access-previews/{{access_preview_id}}/findings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_preview_id
    required    string    path    Unique identifier of an access preview
  --analyzer_id
    required    string    path    Unique identifier of an analyzer
  --filters.[N].criterion.contains.[N]
    optional    array<string>    body    Matching the "contains" operator in the filter
  --filters.[N].criterion.eq.[N]
    optional    array<string>    body    Matching the "eq" operator in the filter
  --filters.[N].criterion.exists
    optional    boolean    body    Matching the "exists" operator in the filter
  --filters.[N].criterion.neq.[N]
    optional    array<string>    body    Matching the "neq" operator in the filter
  --filters.[N].key
    optional    string    body    Filter key.
    - **resource**: resource URN
    - **resource_type**: resource type
    - **resource_owner_account**: resource owner account
    - **is_public**: public access permission
    - **id**: finding ID
    - **status**: finding type
    - **principal_type**
    - **principal_identifier**
    - **change_type**: finding status change
    - **existing_finding_id**: ID of an existing finding
    - **existing_finding_status**: status of an existing finding
    - **condition.g:PrincipalUrn**: principal URN
    - **condition.g:PrincipalId**: principal ID
    - **condition.g:PrincipalAccount**: principal account
    - **condition.g:PrincipalOrgId**: principal organization ID
    - **condition.g:PrincipalOrgPath**: principal organization path
    - **condition.g:PrincipalOrgManagementAccountId**: principal organization management account ID
    - **condition.g:SourceIp**: source IP address
    - **condition.g:SourceVpc**: source VPC
    - **condition.g: SourceVpce**: source VPC endpoint
    - **finding_type**: finding type
  --limit
    optional    integer    body    Maximum number of results on a page
  --marker
    optional    string    body    Page marker
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAMAccessAnalyzer ListAccessPreviewFindings --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAMAccessAnalyzer ListAccessPreviewFindings --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filters": [
      {
        "criterion": {
          "contains": [
            {}
          ],
          "eq": [
            {}
          ],
          "exists": true,
          "neq": [
            {}
          ]
        },
        "key": "resource"
      }
    ],
    "limit": 0,
    "marker": "string"
  },
  "path": {
    "access_preview_id": "value",
    "analyzer_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAMAccessAnalyzer ListAccessPreviewFindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  findings.[N].action.[N]
    array<string>    Operations that allow external principals to use
  findings.[N].change_type
    string    Finding change.
    - **unchanged**: no change
    - **new**: new content
    - **changed**: content updated
  findings.[N].condition.[N].key
    string    Identifier or name of a condition key
  findings.[N].condition.[N].value
    string    Value of the condition key
  findings.[N].created_at
    string    Time when the findings were generated for an access preview
  findings.[N].existing_finding_id
    string    Unique identifier of a finding
  findings.[N].existing_finding_status
    string    Finding status.
    - **active**
    - **archived**
    - **resolved**
  findings.[N].id
    string    Unique identifier of a finding
  findings.[N].is_public
    boolean    Whether the policy that generates findings allows public access to resources
  findings.[N].principal
    string    An external principal that accesses resources in a zone of trust.
  findings.[N].principal.identifier
    string    Identifier of a principal.
  findings.[N].principal.type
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
  findings.[N].resource
    string    Unique identifier of a resource
  findings.[N].resource_owner_account
    string    ID of the account that owns resources
  findings.[N].resource_type
    string    Resource type.
    - **iam:agency**: IAM agency
    - **iam:user**: IAM user
    - **kms:cmk**: DEW shared key
    - **obs:bucket**: OBS bucket
    - **swr:repo**: SWR image repository
    - **cbr:backup**: CBR backup
    - **ims:image**: IMS image
  findings.[N].sources.[N]
    array<string>    Source of findings.
    - **bucket_acl**: bucket ACL
    - **bucket_policy**: bucket policy
  findings.[N].status
    string    Status after the change.
    - **active**
    - **archived**
    - **resolved**
  page_info.current_count
    integer    Number of items on the current page
  page_info.next_marker
    string    If present, it indicates that the available output is more than the output contained in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this operation until the next_marker response returns null.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "findings": [
    {
      "action": [
        "sts::setSourceIdentity",
        "sts::tagSession",
        "sts:agencies:assume"
      ],
      "change_type": "new",
      "condition": [
        {
          "key": "g:PrincipalOrgId",
          "value": "org_id"
        }
      ],
      "created_at": "2023-09-07T07:26:23.440Z",
      "existing_finding_id": null,
      "existing_finding_status": null,
      "id": "{finding_id}",
      "is_public": false,
      "principal": {
        "identifier": "{domain_id}",
        "type": "account"
      },
      "resource": "iam::{domain_id}:agency:{agency_name}",
      "resource_owner_account": "{domain_id}",
      "resource_type": "iam:agency",
      "status": "active"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
