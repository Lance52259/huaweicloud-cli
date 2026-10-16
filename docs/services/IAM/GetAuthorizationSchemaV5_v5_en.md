# GetAuthorizationSchemaV5

This API is used to query the authorization summary of a specified cloud service.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/authorization-schemas/services/{{service_code}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --service_code
    required    string    path    Abbreviation of a service name. The value contains 1 to 56 characters, including only letters, digits, and hyphens (-).
```

## Examples

```bash
hcloud IAM GetAuthorizationSchemaV5/v5 --cli-profile=profileName --service_code=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actions": [
    {
      "access_level": "write",
      "condition_keys": [
        "sts:ExternalId",
        "sts:SourceIdentity",
        "sts:TransitiveTagKeys",
        "sts:AgencySessionName",
        "g:RequestTag/\u003ctag-key\u003e",
        "g:TagKeys",
        "g:SourceAccount",
        "g:SourceUrn",
        "saml:namequalifier",
        "saml:sub",
        "saml:sub_type"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials that you can use to access resources that you might not normally have access to.",
        "zh_CN": "..."
      },
      "name": "sts:agencies:assume",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "saml:namequalifier",
        "saml:sub",
        "saml:sub_type",
        "saml:aud",
        "saml:iss",
        "g:TagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "sts:TransitiveTagKeys",
        "sts:SourceIdentity",
        "sts:AgencySessionName"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials for users who have been authenticated via a SAML authentication response.",
        "zh_CN": "..."
      },
      "name": "sts:agencies:assumeWithSAML",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "oidc:amr",
        "oidc:aud",
        "oidc:sub",
        "oidc:iss",
        "g:TagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "sts:TransitiveTagKeys",
        "sts:SourceIdentity",
        "sts:AgencySessionName"
      ],
      "description": {
        "en_US": "Grants permission to obtain a set of temporary security credentials for users who have been authenticated with a OIDC provider token.",
        "zh_CN": "..."
      },
      "name": "sts:agencies:assumeWithOIDC",
      "permission_only": false,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:RequestContextProviders",
        "sts:RequestContext/\u003ccontext-key\u003e"
      ],
      "description": {
        "en_US": "Grants permission to set trusted context on a STS session.",
        "zh_CN": "..."
      },
      "name": "sts::setContext",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "description": {
        "en_US": "Grants permission to create a context assertion.",
        "zh_CN": "..."
      },
      "name": "sts::createContextAssertion",
      "permission_only": false,
      "resources": [
        {
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:contextProvider:\u003cprovider-name\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "description": {
        "en_US": "Grants permission to decode additional information about the authorization status of a request from an encoded message returned in response to a request.",
        "zh_CN": "..."
      },
      "name": "sts::decodeAuthorizationMessage",
      "permission_only": false
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:SourceIdentity"
      ],
      "description": {
        "en_US": "Grants permission to set a source identity on a STS session.",
        "zh_CN": "..."
      },
      "name": "sts::setSourceIdentity",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "tagging",
      "condition_keys": [
        "sts:TransitiveTagKeys",
        "g:RequestTag/\u003ctag-key\u003e",
        "g:TagKeys"
      ],
      "description": {
        "en_US": "Grants permission to add tags to a STS session.",
        "zh_CN": "..."
      },
      "name": "sts::tagSession",
      "permission_only": true,
      "resources": [
        {
          "condition_keys": [
            "g:ResourceTag/\u003ctag-key\u003e"
          ],
          "required": true,
          "urn_template": "iam::\u003caccount-id\u003e:agency:\u003cagency-name-with-path\u003e"
        }
      ]
    },
    {
      "access_level": "write",
      "condition_keys": [
        "sts:DurationTime",
        "sts:ServiceName"
      ],
      "description": {
        "en_US": "Grants permission to get the service bearer token.",
        "zh_CN": "..."
      },
      "name": "sts::createServiceBearerToken",
      "permission_only": true
    }
  ],
  "conditions": [
    {
      "description": {
        "en_US": "Filters access by the context provider URNs.",
        "zh_CN": "..."
      },
      "key": "sts:RequestContextProviders",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the session context key-value pairs embedded in the signed context assertion.",
        "zh_CN": "..."
      },
      "key": "sts:RequestContext/\u003ccontext-key\u003e",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the external ID that is passed in the request.",
        "zh_CN": "..."
      },
      "key": "sts:ExternalId",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the source identity that is passed in the request.",
        "zh_CN": "..."
      },
      "key": "sts:SourceIdentity",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the transitive tag keys that are passed in the request.",
        "zh_CN": "..."
      },
      "key": "sts:TransitiveTagKeys",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the agency session name required when you assume an agency.",
        "zh_CN": "..."
      },
      "key": "sts:AgencySessionName",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the duration times when you create a bearer token.",
        "zh_CN": "..."
      },
      "key": "sts:DurationTime",
      "multi_valued": false,
      "value_type": "numeric"
    },
    {
      "description": {
        "en_US": "Filters access by the service name when you create a bearer token.",
        "zh_CN": "..."
      },
      "key": "sts:ServiceName",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the hash value of the issuer, account ID, and friendly name.",
        "zh_CN": "..."
      },
      "key": "saml:namequalifier",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the subject of the claim (the SAML user ID).",
        "zh_CN": "..."
      },
      "key": "saml:sub",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the value persistent, transient, or the full Format URI.",
        "zh_CN": "..."
      },
      "key": "saml:sub_type",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the endpoint URL to which SAML assertions are presented.",
        "zh_CN": "..."
      },
      "key": "saml:aud",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by on the issuer, which is represented by a URN.",
        "zh_CN": "..."
      },
      "key": "saml:iss",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the amr claim.",
        "zh_CN": "..."
      },
      "key": "oidc:amr",
      "multi_valued": true,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the azp claim if it is present; otherwise, filters by the aud claim.",
        "zh_CN": "..."
      },
      "key": "oidc:aud",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the sub claim.",
        "zh_CN": "..."
      },
      "key": "oidc:sub",
      "multi_valued": false,
      "value_type": "string"
    },
    {
      "description": {
        "en_US": "Filters access by the iss claim.",
        "zh_CN": "..."
      },
      "key": "oidc:iss",
      "multi_valued": false,
      "value_type": "string"
    }
  ],
  "operations": [
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assume",
      "operation_id": "AssumeAgency"
    },
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assumeWithSAML",
      "operation_id": "AssumeAgencyWithSAML"
    },
    {
      "dependent_actions": [
        "sts::tagSession",
        "sts::setSourceIdentity"
      ],
      "operation_action": "sts:agencies:assumeWithOIDC",
      "operation_id": "AssumeAgencyWithOIDC"
    },
    {
      "operation_action": "sts::decodeAuthorizationMessage",
      "operation_id": "DecodeAuthorizationMessage"
    },
    {
      "operation_action": "sts::createContextAssertion",
      "operation_id": "CreateContextAssertion"
    }
  ],
  "resources": [
    {
      "type_name": "assumed-agency",
      "urn_template": "sts::\u003caccount-id\u003e:assumed-agency:\u003cagency-name\u003e/\u003csession-name\u003e"
    }
  ],
  "version": "v1"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
