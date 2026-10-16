# getCoreV1APIResources

get available resources

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /api/v1`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud CCI getCoreV1APIResources/v1 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  groupVersion
    string    groupVersion is the group and version this APIResourceList isfor.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  resources.[N].categories.[N]
    array<string>    categories is a list of the grouped resources this resource belongsto (e.g. 'all')
  resources.[N].group
    string    group is the preferred group of the resource.  Empty implies the group of the containing resource list. For subresources, this may have a different value, for example: Scale".
  resources.[N].kind
    string    kind is the kind for the resource (e.g. 'Foo' is the kind fora resource 'foo')
  resources.[N].name
    string    name is the plural name of the resource.
  resources.[N].namespaced
    boolean    namespaced indicates if a resource is namespaced or not.
  resources.[N].shortNames.[N]
    array<string>    shortNames is a list of suggested short names of the resource.
  resources.[N].singularName
    string    singularName is the singular name of the resource. This allowsclients to handle plural and singular opaquely. The singularName is morecorrect for reporting status on a single item and both singular and pluralare allowed from the kubectl CLI interface.
  resources.[N].storageVersionHash
    string    The hash value of the storage version, the version this resourceis converted to when written to the data store. Value must be treated asopaque by clients. Only equality comparison on the value is valid. Thisis an alpha feature and may change or be removed in the future. The fieldis populated by the apiserver only if the StorageVersionHash feature gateis enabled. This field will remain optional even if it graduates.
  resources.[N].verbs.[N]
    array<string>    verbs is a list of supported kube verbs (this includes get, list,watch, create, update, patch, delete, deletecollection, and proxy)
  resources.[N].version
    string    version is the preferred version of the resource.  Empty implies the version of the containing resource list For subresources, this may have a different value, for example: v1 (while inside a v1beta1 version of the core resource's group)".
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groupVersion": "v1",
  "kind": "APIResourceList",
  "resources": [
    {
      "kind": "ConfigMap",
      "name": "configmaps",
      "namespaced": true,
      "shortNames": [
        "cm"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Endpoints",
      "name": "endpoints",
      "namespaced": true,
      "shortNames": [
        "ep"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Event",
      "name": "events",
      "namespaced": true,
      "shortNames": [
        "ev"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Namespace",
      "name": "namespaces",
      "namespaced": false,
      "shortNames": [
        "ns"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "PersistentVolumeClaim",
      "name": "persistentvolumeclaims",
      "namespaced": true,
      "shortNames": [
        "pvc"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "categories": [
        "all"
      ],
      "kind": "Pod",
      "name": "pods",
      "namespaced": true,
      "shortNames": [
        "po"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Pod",
      "name": "pods/exec",
      "namespaced": true,
      "singularName": "",
      "verbs": []
    },
    {
      "kind": "Pod",
      "name": "pods/log",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get"
      ]
    },
    {
      "kind": "Pod",
      "name": "pods/status",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get",
        "patch",
        "update"
      ]
    },
    {
      "kind": "ResourceQuota",
      "name": "resourcequotas",
      "namespaced": true,
      "shortNames": [
        "quota"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Secret",
      "name": "secrets",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "deletecollection",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "categories": [
        "all"
      ],
      "kind": "Service",
      "name": "services",
      "namespaced": true,
      "shortNames": [
        "svc"
      ],
      "singularName": "",
      "verbs": [
        "create",
        "delete",
        "get",
        "list",
        "patch",
        "update",
        "watch"
      ]
    },
    {
      "kind": "Service",
      "name": "services/status",
      "namespaced": true,
      "singularName": "",
      "verbs": [
        "get",
        "patch",
        "update"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
