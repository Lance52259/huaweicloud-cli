# listNamespacedHorizontalPodAutoscalers

This API is used to query details about all HorizontalPodAutoscalers in a specified namespace.

- Service: CCI (CCI)
- API Version: v2
- Request: `GET /apis/cci/v2/namespaces/{{namespace}}/horizontalpodautoscalers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
```

## Examples

```bash
hcloud CCI listNamespacedHorizontalPodAutoscalers/v2 --cli-profile=profileName --namespace=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  items.[N].kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  items.[N].metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  items.[N].metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  items.[N].metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  items.[N].metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  items.[N].metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  items.[N].metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  items.[N].metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  items.[N].metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  items.[N].metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  items.[N].metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  items.[N].metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  items.[N].metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  items.[N].metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  items.[N].spec.behavior.scaleDown.policies.[N].periodSeconds
    integer    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  items.[N].spec.behavior.scaleDown.policies.[N].type
    string    Type is used to specify the scaling policy.
  items.[N].spec.behavior.scaleDown.policies.[N].value
    integer    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  items.[N].spec.behavior.scaleDown.selectPolicy
    string    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  items.[N].spec.behavior.scaleDown.stabilizationWindowSeconds
    integer    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  items.[N].spec.behavior.scaleUp.policies.[N].periodSeconds
    integer    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  items.[N].spec.behavior.scaleUp.policies.[N].type
    string    Type is used to specify the scaling policy.
  items.[N].spec.behavior.scaleUp.policies.[N].value
    integer    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  items.[N].spec.behavior.scaleUp.selectPolicy
    string    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  items.[N].spec.behavior.scaleUp.stabilizationWindowSeconds
    integer    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  items.[N].spec.maxReplicas
    integer    maxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up. It cannot be less that minReplicas.
  items.[N].spec.metrics.[N].resource.name
    string    name is the name of the resource in question.
  items.[N].spec.metrics.[N].resource.target.averageUtilization
    integer    averageUtilization is the target value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods. Currently only valid for Resource metric source type
  items.[N].spec.metrics.[N].resource.target.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].spec.metrics.[N].resource.target.type
    string    type represents whether the metric type is Utilization, Value, or AverageValue
  items.[N].spec.metrics.[N].resource.target.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].spec.metrics.[N].type
    string    type is the type of metric source.  CCI only support type "Resource" now.
  items.[N].spec.minReplicas
    integer    minReplicas is the lower limit for the number of replicas to which the autoscaler can scale down.  It defaults to 1 pod.  minReplicas is allowed to be 0 if the alpha feature gate HPAScaleToZero is enabled and at least one Object or External metric is configured.  Scaling is active as long as at least one metric value is available.
  items.[N].spec.scaleTargetRef.apiVersion
    string    API version of the referent
  items.[N].spec.scaleTargetRef.kind
    string    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  items.[N].spec.scaleTargetRef.name
    string    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].status.conditions.[N].message
    string    message is a human-readable explanation containing details about the transition
  items.[N].status.conditions.[N].reason
    string    reason is the reason for the condition's last transition.
  items.[N].status.conditions.[N].status
    string    status is the status of the condition (True, False, Unknown)
  items.[N].status.conditions.[N].type
    string    type describes the current condition
  items.[N].status.currentMetrics.[N].containerResource.container
    string    Container is the name of the container in the pods of the scaling target
  items.[N].status.currentMetrics.[N].containerResource.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  items.[N].status.currentMetrics.[N].containerResource.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].containerResource.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].containerResource.name
    string    Name is the name of the resource in question.
  items.[N].status.currentMetrics.[N].external.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  items.[N].status.currentMetrics.[N].external.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].external.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].external.metric.name
    string    name is the name of the given metric
  items.[N].status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].status.currentMetrics.[N].external.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].status.currentMetrics.[N].object.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  items.[N].status.currentMetrics.[N].object.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].object.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].object.describedObject.apiVersion
    string    API version of the referent
  items.[N].status.currentMetrics.[N].object.describedObject.kind
    string    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  items.[N].status.currentMetrics.[N].object.describedObject.name
    string    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  items.[N].status.currentMetrics.[N].object.metric.name
    string    name is the name of the given metric
  items.[N].status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].status.currentMetrics.[N].object.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].status.currentMetrics.[N].pods.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  items.[N].status.currentMetrics.[N].pods.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].pods.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].pods.metric.name
    string    name is the name of the given metric
  items.[N].status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  items.[N].status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  items.[N].status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  items.[N].status.currentMetrics.[N].pods.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  items.[N].status.currentMetrics.[N].resource.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  items.[N].status.currentMetrics.[N].resource.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].resource.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  items.[N].status.currentMetrics.[N].resource.name
    string    Name is the name of the resource in question.
  items.[N].status.currentMetrics.[N].type
    string    type is the type of metric source.  It will be one of "ContainerResource", "External", "Object", "Pods" or "Resource", each corresponds to a matching field in the object. Note: "ContainerResource" type is available on when the feature-gate HPAContainerMetrics is enabled
  items.[N].status.currentReplicas
    integer    currentReplicas is current number of replicas of pods managed by this autoscaler, as last seen by the autoscaler.
  items.[N].status.desiredReplicas
    integer    desiredReplicas is the desired number of replicas of pods managed by this autoscaler, as last calculated by the autoscaler.
  items.[N].status.lastScaleTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  items.[N].status.observedGeneration
    integer    observedGeneration is the most recent generation observed by this autoscaler.
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.continue
    string    continue may be set if the user set a limit on the number of items returned, and indicates that the server has more data available. The value is opaque and may be used to issue another request to the endpoint that served this list to retrieve the next set of available objects. Continuing a consistent list may not be possible if the server configuration has changed or more than a few minutes have passed. The resourceVersion field returned when using this continue value will be identical to the value in the first response, unless you have received this token from an error message.
  metadata.remainingItemCount
    integer    remainingItemCount is the number of subsequent items in the list which are not included in this list response. If the list request contained label or field selectors, then the number of remaining items is unknown and the field will be left unset and omitted during serialization. If the list is complete (either because it is not chunking or because this is the last chunk), then there are no more remaining items and this field will be left unset and omitted during serialization. Servers older than v1.15 do not set this field. The intended use of the remainingItemCount is *estimating* the size of a collection. Clients should not rely on the remainingItemCount to be set or to be exact.
  metadata.resourceVersion
    string    String that identifies the server's internal version of this object that can be used by clients to determine when objects have changed. Value must be treated as opaque by clients and passed unmodified back to the server. Populated by the system. Read-only. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "cci/v2",
  "items": [
    {
      "metadata": {
        "annotations": {
          "tenant.cci.io/tenant-id": "08a2*************************c03"
        },
        "creationTimestamp": "2026-08-18T08:44:00Z",
        "name": "test",
        "namespace": "test",
        "resourceVersion": "90646058",
        "uid": "bec40f6e-d14c-4ce8-b2ed-4d2653621386"
      },
      "spec": {
        "maxReplicas": 2,
        "metrics": [
          {
            "resource": {
              "name": "cpu",
              "target": {
                "averageUtilization": 1,
                "type": "Utilization"
              }
            },
            "type": "Resource"
          }
        ],
        "minReplicas": 1,
        "scaleTargetRef": {
          "apiVersion": "cci/v2",
          "kind": "Deployment",
          "name": "test"
        }
      },
      "status": {
        "conditions": [
          {
            "lastTransitionTime": "2026-08-18T08:44:15Z",
            "message": "recent recommendations were higher than current one, applying the highest recent recommendation",
            "reason": "ScaleDownStabilized",
            "status": "True",
            "type": "AbleToScale"
          },
          {
            "lastTransitionTime": "2026-08-18T08:44:15Z",
            "message": "the HPA was able to successfully calculate a replica count from cpu resource utilization (percentage of request)",
            "reason": "ValidMetricFound",
            "status": "True",
            "type": "ScalingActive"
          },
          {
            "lastTransitionTime": "2026-08-18T08:44:15Z",
            "message": "the desired count is within the acceptable range",
            "reason": "DesiredWithinRange",
            "status": "False",
            "type": "ScalingLimited"
          }
        ],
        "currentMetrics": [
          {
            "resource": {
              "current": {
                "averageUtilization": 0,
                "averageValue": "0"
              },
              "name": "cpu"
            },
            "type": "Resource"
          }
        ],
        "currentReplicas": 1,
        "desiredReplicas": 1
      }
    }
  ],
  "kind": "HorizontalPodAutoscalerList",
  "metadata": {
    "resourceVersion": "90646099"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
