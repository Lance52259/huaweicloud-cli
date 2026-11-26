# deleteCoreV1CollectionNamespacedSecret

This API is used to delete all secrets in a specified namespace.

- Service: CCI (CCI)
- API Version: v1
- Request: `DELETE /api/v1/namespaces/{{namespace}}/secrets`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --continue
    optional    string    query    The continue option should be set when retrieving more results from the server. Since this value is server defined, clients may only use the continue value from a previous query result with identical query parameters (except for the value of continue) and the server may reject a continue value it does not recognize. If the specified continue value is no longer valid whether due to expiration (generally five to fifteen minutes) or a configuration change on the server, the server will respond with a 410 ResourceExpired error together with a continue token. If the client needs a consistent list, it must restart their list without the continue field. Otherwise, the client may send another list request with the token received with the 410 error, the server will respond with a list starting from the next key, but from the latest snapshot, which is inconsistent from the previous list results - objects that are created, modified, or deleted after the first list request will be included in the response, as long as their keys are after the "next key".
    
    This field is not supported when watch is true. Clients may start a watch from the last resourceVersion value returned by the server and not miss any modifications.
  --dryRun
    optional    string    query    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --fieldSelector
    optional    string    query    A selector to restrict the list of returned objects by theirfields. Defaults to everything.
  --gracePeriodSeconds
    optional    integer    query    The duration in seconds before the object should be deleted.Value must be non-negative integer. The value zero indicates delete immediately.If this value is nil, the default grace period for the specified type willbe used. Defaults to a per object value if not specified. zero means deleteimmediately.
  --labelSelector
    optional    string    query    A selector to restrict the list of returned objects by theirlabels. Defaults to everything.
  --limit
    optional    integer    query    limit is a maximum number of responses to return for a list call. If more items exist, the server will set the `continue` field on the list metadata to a value that can be used with the same initial query to retrieve the next set of results. Setting a limit may return fewer than the requested amount of items (up to zero items) in the event all requested objects are filtered out and clients should only use the presence of the continue field to determine whether more results are available. Servers may choose not to support the limit argument and will return all of the available results. If limit is specified and the continue field is empty, clients may assume that no more results are available. This field is not supported if watch is true.
    
    The server guarantees that the objects returned when using continue will be identical to issuing a single list call without a limit - that is, no objects created, modified, or deleted after the first request is issued will be included in any subsequent continued requests. This is sometimes referred to as a consistent snapshot, and ensures that a client that is using limit to receive smaller chunks of a very large result can ensure they see all possible objects. If objects are updated during a chunked list the version of the object that was present at the time the first list result was calculated is returned.
  --orphanDependents
    optional    boolean    query    Deprecated: please use the PropagationPolicy, this field will be deprecated in 1.7. Should the dependent objects be orphaned. If true/false, the "orphan" finalizer will be added to/removed from the object's finalizers list. Either this field or PropagationPolicy may be set, but not both.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --propagationPolicy
    optional    string    query    Whether and how garbage collection will be performed. Either this field or OrphanDependents may be set, but not both. The default policy is decided by the existing finalizer set in the metadata.finalizers and the resource-specific default policy. Acceptable values are: 'Orphan' - orphan the dependents; 'Background' - allow the garbage collector to delete the dependents in the background; 'Foreground' - a cascading policy that deletes all dependents in the foreground.
  --resourceVersion
    optional    string    query    resourceVersion sets a constraint on what resource versions a request may be served from. See https://kubernetes.io/docs/reference/using-api/api-concepts/#resource-versions for details.
    
    Defaults to unset
  --resourceVersionMatch
    optional    string    query    resourceVersionMatch determines how resourceVersion is applied to list calls. It is highly recommended that resourceVersionMatch be set for list calls where resourceVersion is set See https://kubernetes.io/docs/reference/using-api/api-concepts/#resource-versions for details.
    
    Defaults to unset
  --timeoutSeconds
    optional    integer    query    Timeout for the list/watch call. This limits the duration ofthe call, regardless of any activity or inactivity.
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --dryRun.[N]
    optional    array<string>    body    When present, indicates that modifications should not be persisted. An invalid or unrecognized dryRun directive will result in an error response and no further processing of the request. Valid values are: - All: all dry run stages will be processed
  --gracePeriodSeconds
    optional    integer    body    The duration in seconds before the object should be deleted.Value must be non-negative integer. The value zero indicates delete immediately.If this value is nil, the default grace period for the specified type willbe used. Defaults to a per object value if not specified. zero means deleteimmediately.
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --orphanDependents
    optional    boolean    body    Deprecated: please use the PropagationPolicy, this field will be deprecated in 1.7. Should the dependent objects be orphaned. If true/false, the "orphan" finalizer will be added to/removed from the object's finalizers list. Either this field or PropagationPolicy may be set, but not both.
  --preconditions.resourceVersion
    optional    string    body    Specifies the target ResourceVersion
  --preconditions.uid
    optional    string    body    Specifies the target UID.
  --propagationPolicy
    optional    string    body    Whether and how garbage collection will be performed. Either this field or OrphanDependents may be set, but not both. The default policy is decided by the existing finalizer set in the metadata.finalizers and the resource-specific default policy. Acceptable values are: 'Orphan' - orphan the dependents; 'Background' - allow the garbage collector to delete the dependents in the background; 'Foreground' - a cascading policy that deletes all dependents in the foreground.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI deleteCoreV1CollectionNamespacedSecret/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI deleteCoreV1CollectionNamespacedSecret/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "dryRun": [
      {}
    ],
    "gracePeriodSeconds": 0,
    "kind": "string",
    "orphanDependents": true,
    "preconditions": {
      "resourceVersion": "string",
      "uid": "string"
    },
    "propagationPolicy": "string"
  },
  "path": {
    "namespace": "value"
  },
  "query": {
    "continue": "value",
    "dryRun": "value",
    "fieldSelector": "value",
    "gracePeriodSeconds": 1,
    "labelSelector": "value",
    "limit": 1,
    "orphanDependents": true,
    "pretty": "value",
    "propagationPolicy": "value",
    "resourceVersion": "value",
    "resourceVersionMatch": "value",
    "timeoutSeconds": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI deleteCoreV1CollectionNamespacedSecret/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  code
    integer    Suggested HTTP return code for this status, 0 if not set.
  details.causes.[N].field
    string    The field of the resource that has caused this error, as named by its JSON serialization. May include dot and postfix notation for nested attributes. Arrays are zero-indexed.  Fields may appear more than once in an array of causes due to fields having multiple errors. Optional.
    
    Examples:
      "name" - the field "name" on the current resource
      "items[0].name" - the field "name" on the first array entry in "items"
  details.causes.[N].message
    string    A human-readable description of the cause of the error. Thisfield may be presented as-is to a reader.
  details.causes.[N].reason
    string    A machine-readable description of the cause of the error. Ifthis value is empty there is no information available.
  details.group
    string    The group attribute of the resource associated with the statusStatusReason.
  details.kind
    string    The kind attribute of the resource associated with the status StatusReason. On some operations may differ from the requested resource Kind. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  details.name
    string    The name attribute of the resource associated with the statusStatusReason (when there is a single name which can be described).
  details.retryAfterSeconds
    integer    If specified, the time in seconds before the operation shouldbe retried. Some errors may indicate the client must take an alternate action- for those errors this field may indicate how long to wait before takingthe alternate action.
  details.uid
    string    UID of the resource. (when there is a single resource which can be described). More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  message
    string    A human-readable description of the status of this operation.
  metadata.continue
    string    continue may be set if the user set a limit on the number ofitems returned, and indicates that the server has more data available. Thevalue is opaque and may be used to issue another request to the endpointthat served this list to retrieve the next set of available objects. Continuinga consistent list may not be possible if the server configuration has changedor more than a few minutes have passed. The resourceVersion field returnedwhen using this continue value will be identical to the value in the firstresponse, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the listwhich are not included in this list response. If the list request containedlabel or field selectors, then the number of remaining items is unknownand the field will be left unset and omitted during serialization. If thelist is complete (either because it is not chunking or because this is thelast chunk), then there are no more remaining items and this field willbe left unset and omitted during serialization. Servers older than v1.15do not set this field. The intended use of the remainingItemCount is *estimating*the size of a collection. Clients should not rely on the remainingItemCountto be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    selfLink is a URL representing this object. Populated by the system. Read-only.
    
    DEPRECATED Kubernetes will stop propagating this field in 1.20 release and the field is planned to be removed in 1.21 release.
  reason
    string    A machine-readable description of why this operation is in the"Failure" status. If this value is empty there is no information available.A Reason clarifies an HTTP status code but does not override it.
  status
    string    Status of the operation. One of: "Success" or "Failure". More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#spec-and-status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "data": {
        "data_key_1": "dGVzdA==",
        "data_key_10": "dGVzdA==",
        "data_key_2": "dGVzdA==",
        "data_key_3": "dGVzdA==",
        "data_key_4": "dGVzdA==",
        "data_key_5": "dGVzdA==",
        "data_key_6": "dGVzdA==",
        "data_key_7": "dGVzdA==",
        "data_key_8": "dGVzdA==",
        "data_key_9": "dGVzdA=="
      },
      "metadata": {
        "annotations": {
          "description": "",
          "secret.cci.io/namespace-uid": "c1bbdefd-c577-11e9-9355-dc9914fb58e0"
        },
        "creationTimestamp": "2019-09-03T07:29:57Z",
        "labels": {
          "label_key": "label_value"
        },
        "name": "secret-1",
        "namespace": "testvipchange2",
        "resourceVersion": "39601847",
        "selfLink": "/api/v1/namespaces/testvipchange2/secrets/secret-1",
        "uid": "a1bfe325-ce1c-11e9-83db-dc9914fb58e0"
      },
      "type": "Opaque"
    },
    {
      "data": {
        "data_key_1": "dGVzdA==",
        "data_key_10": "dGVzdA==",
        "data_key_2": "dGVzdA==",
        "data_key_3": "dGVzdA==",
        "data_key_4": "dGVzdA==",
        "data_key_5": "dGVzdA==",
        "data_key_6": "dGVzdA==",
        "data_key_7": "dGVzdA==",
        "data_key_8": "dGVzdA==",
        "data_key_9": "dGVzdA=="
      },
      "metadata": {
        "annotations": {
          "description": "",
          "secret.cci.io/namespace-uid": "c1bbdefd-c577-11e9-9355-dc9914fb58e0"
        },
        "creationTimestamp": "2019-09-03T07:29:58Z",
        "labels": {
          "label_key": "label_value"
        },
        "name": "secret-3",
        "namespace": "testvipchange2",
        "resourceVersion": "39601852",
        "selfLink": "/api/v1/namespaces/testvipchange2/secrets/secret-3",
        "uid": "a1cbf6a2-ce1c-11e9-83db-dc9914fb58e0"
      },
      "type": "Opaque"
    }
  ],
  "kind": "SecretList",
  "metadata": {
    "resourceVersion": "39602472",
    "selfLink": "/api/v1/namespaces/testvipchange2/secrets"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
