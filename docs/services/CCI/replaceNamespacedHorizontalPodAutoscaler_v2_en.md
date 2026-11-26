# replaceNamespacedHorizontalPodAutoscaler

This API is used to replace a specified HorizontalPodAutoscaler in a specified namespace.

The following fields can be updated:

- spec.maxReplicas
- spec.minReplicas
- spec.metrics

- Service: CCI (CCI)
- API Version: v2
- Request: `PUT /apis/cci/v2/namespaces/{{namespace}}/horizontalpodautoscalers/{{name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the HorizontalPodAutoscaler
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  --metadata.creationTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --metadata.deletionGracePeriodSeconds
    optional    integer    body    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  --metadata.deletionTimestamp
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --metadata.finalizers.[N]
    optional    array<string>    body    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.generation
    optional    integer    body    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --metadata.ownerReferences.[N].apiVersion
    optional    string    body    API version of the referent.
  --metadata.ownerReferences.[N].blockOwnerDeletion
    optional    boolean    body    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  --metadata.ownerReferences.[N].controller
    optional    boolean    body    If true, this reference points to the managing controller.
  --metadata.ownerReferences.[N].kind
    optional    string    body    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.ownerReferences.[N].name
    optional    string    body    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.ownerReferences.[N].uid
    optional    string    body    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --metadata.resourceVersion
    optional    string    body    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  --metadata.selfLink
    optional    string    body    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  --metadata.uid
    optional    string    body    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  --spec.behavior.scaleDown.policies.[N].periodSeconds
    optional    integer    body    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  --spec.behavior.scaleDown.policies.[N].type
    optional    string    body    Type is used to specify the scaling policy.
  --spec.behavior.scaleDown.policies.[N].value
    optional    integer    body    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  --spec.behavior.scaleDown.selectPolicy
    optional    string    body    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  --spec.behavior.scaleDown.stabilizationWindowSeconds
    optional    integer    body    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  --spec.behavior.scaleUp.policies.[N].periodSeconds
    optional    integer    body    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  --spec.behavior.scaleUp.policies.[N].type
    optional    string    body    Type is used to specify the scaling policy.
  --spec.behavior.scaleUp.policies.[N].value
    optional    integer    body    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  --spec.behavior.scaleUp.selectPolicy
    optional    string    body    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  --spec.behavior.scaleUp.stabilizationWindowSeconds
    optional    integer    body    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  --spec.maxReplicas
    optional    integer    body    maxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up. It cannot be less that minReplicas.
  --spec.metrics.[N].resource.name
    optional    string    body    name is the name of the resource in question.
  --spec.metrics.[N].resource.target.averageUtilization
    optional    integer    body    averageUtilization is the target value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods. Currently only valid for Resource metric source type
  --spec.metrics.[N].resource.target.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --spec.metrics.[N].resource.target.type
    optional    string    body    type represents whether the metric type is Utilization, Value, or AverageValue
  --spec.metrics.[N].resource.target.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --spec.metrics.[N].type
    optional    string    body    type is the type of metric source.  CCI only support type "Resource" now.
  --spec.minReplicas
    optional    integer    body    minReplicas is the lower limit for the number of replicas to which the autoscaler can scale down.  It defaults to 1 pod.  minReplicas is allowed to be 0 if the alpha feature gate HPAScaleToZero is enabled and at least one Object or External metric is configured.  Scaling is active as long as at least one metric value is available.
  --spec.scaleTargetRef.apiVersion
    optional    string    body    API version of the referent
  --spec.scaleTargetRef.kind
    optional    string    body    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  --spec.scaleTargetRef.name
    optional    string    body    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --status.conditions.[N].lastTransitionTime
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --status.conditions.[N].message
    optional    string    body    message is a human-readable explanation containing details about the transition
  --status.conditions.[N].reason
    optional    string    body    reason is the reason for the condition's last transition.
  --status.conditions.[N].status
    optional    string    body    status is the status of the condition (True, False, Unknown)
  --status.conditions.[N].type
    optional    string    body    type describes the current condition
  --status.currentMetrics.[N].containerResource.container
    optional    string    body    Container is the name of the container in the pods of the scaling target
  --status.currentMetrics.[N].containerResource.current.averageUtilization
    optional    integer    body    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  --status.currentMetrics.[N].containerResource.current.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].containerResource.current.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].containerResource.name
    optional    string    body    Name is the name of the resource in question.
  --status.currentMetrics.[N].external.current.averageUtilization
    optional    integer    body    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  --status.currentMetrics.[N].external.current.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].external.current.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].external.metric.name
    optional    string    body    name is the name of the given metric
  --status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --status.currentMetrics.[N].external.metric.selector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --status.currentMetrics.[N].object.current.averageUtilization
    optional    integer    body    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  --status.currentMetrics.[N].object.current.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].object.current.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].object.describedObject.apiVersion
    optional    string    body    API version of the referent
  --status.currentMetrics.[N].object.describedObject.kind
    optional    string    body    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  --status.currentMetrics.[N].object.describedObject.name
    optional    string    body    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --status.currentMetrics.[N].object.metric.name
    optional    string    body    name is the name of the given metric
  --status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --status.currentMetrics.[N].object.metric.selector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --status.currentMetrics.[N].pods.current.averageUtilization
    optional    integer    body    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  --status.currentMetrics.[N].pods.current.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].pods.current.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].pods.metric.name
    optional    string    body    name is the name of the given metric
  --status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --status.currentMetrics.[N].pods.metric.selector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --status.currentMetrics.[N].resource.current.averageUtilization
    optional    integer    body    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  --status.currentMetrics.[N].resource.current.averageValue
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].resource.current.value
    optional    string    body    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  --status.currentMetrics.[N].resource.name
    optional    string    body    Name is the name of the resource in question.
  --status.currentMetrics.[N].type
    optional    string    body    type is the type of metric source.  It will be one of "ContainerResource", "External", "Object", "Pods" or "Resource", each corresponds to a matching field in the object. Note: "ContainerResource" type is available on when the feature-gate HPAContainerMetrics is enabled
  --status.currentReplicas
    optional    integer    body    currentReplicas is current number of replicas of pods managed by this autoscaler, as last seen by the autoscaler.
  --status.desiredReplicas
    optional    integer    body    desiredReplicas is the desired number of replicas of pods managed by this autoscaler, as last calculated by the autoscaler.
  --status.lastScaleTime
    optional    string    body    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  --status.observedGeneration
    optional    integer    body    observedGeneration is the most recent generation observed by this autoscaler.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI replaceNamespacedHorizontalPodAutoscaler/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI replaceNamespacedHorizontalPodAutoscaler/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "deletionGracePeriodSeconds": 0,
      "deletionTimestamp": "string",
      "finalizers": [
        {}
      ],
      "generateName": "string",
      "generation": 0,
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "namespace": "string",
      "ownerReferences": [
        {
          "apiVersion": "string",
          "blockOwnerDeletion": true,
          "controller": true,
          "kind": "string",
          "name": "string",
          "uid": "string"
        }
      ],
      "resourceVersion": "string",
      "selfLink": "string",
      "uid": "string"
    },
    "spec": {
      "behavior": {
        "scaleDown": {
          "policies": [
            {
              "periodSeconds": 0,
              "type": "string",
              "value": 0
            }
          ],
          "selectPolicy": "string",
          "stabilizationWindowSeconds": 0
        },
        "scaleUp": {
          "policies": [
            {
              "periodSeconds": 0,
              "type": "string",
              "value": 0
            }
          ],
          "selectPolicy": "string",
          "stabilizationWindowSeconds": 0
        }
      },
      "maxReplicas": 0,
      "metrics": [
        {
          "resource": {
            "name": "string",
            "target": {
              "averageUtilization": 0,
              "averageValue": "string",
              "type": "string",
              "value": "string"
            }
          },
          "type": "string"
        }
      ],
      "minReplicas": 0,
      "scaleTargetRef": {
        "apiVersion": "string",
        "kind": "string",
        "name": "string"
      }
    },
    "status": {
      "conditions": [
        {
          "lastTransitionTime": "string",
          "message": "string",
          "reason": "string",
          "status": "string",
          "type": "string"
        }
      ],
      "currentMetrics": [
        {
          "containerResource": {
            "container": "string",
            "current": {
              "averageUtilization": 0,
              "averageValue": "string",
              "value": "string"
            },
            "name": "string"
          },
          "external": {
            "current": {
              "averageUtilization": 0,
              "averageValue": "string",
              "value": "string"
            },
            "metric": {
              "name": "string",
              "selector": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "string",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchLabels": {
                  "{*}": "value"
                }
              }
            }
          },
          "object": {
            "current": {
              "averageUtilization": 0,
              "averageValue": "string",
              "value": "string"
            },
            "describedObject": {
              "apiVersion": "string",
              "kind": "string",
              "name": "string"
            },
            "metric": {
              "name": "string",
              "selector": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "string",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchLabels": {
                  "{*}": "value"
                }
              }
            }
          },
          "pods": {
            "current": {
              "averageUtilization": 0,
              "averageValue": "string",
              "value": "string"
            },
            "metric": {
              "name": "string",
              "selector": {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "string",
                    "values": [
                      {}
                    ]
                  }
                ],
                "matchLabels": {
                  "{*}": "value"
                }
              }
            }
          },
          "resource": {
            "current": {
              "averageUtilization": 0,
              "averageValue": "string",
              "value": "string"
            },
            "name": "string"
          },
          "type": "string"
        }
      ],
      "currentReplicas": 0,
      "desiredReplicas": 0,
      "lastScaleTime": "string",
      "observedGeneration": 0
    }
  },
  "path": {
    "name": "value",
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI replaceNamespacedHorizontalPodAutoscaler/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  kind
    string    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.annotations.{*}
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. More info: http://kubernetes.io/docs/user-guide/annotations
  metadata.creationTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.deletionGracePeriodSeconds
    integer    Number of seconds allowed for this object to gracefully terminate before it will be removed from the system. Only set when deletionTimestamp is also set. May only be shortened. Read-only.
  metadata.deletionTimestamp
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  metadata.finalizers.[N]
    array<string>    Must be empty before the object is deleted from the registry. Each entry is an identifier for the responsible component that will remove the entry from the list. If the deletionTimestamp of the object is non-nil, entries in this list can only be removed. Finalizers may be processed and removed in any order.  Order is NOT enforced because it introduces significant risk of stuck finalizers. finalizers is a shared field, any actor with permission can reorder it. If the finalizer list is processed in order, then this can lead to a situation in which the component responsible for the first finalizer in the list is waiting for a signal (field value, external system, or other) produced by a component responsible for a finalizer later in the list, resulting in a deadlock. Without enforced ordering finalizers are free to order amongst themselves and are not vulnerable to ordering changes in the list.
  metadata.generateName
    string    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  metadata.generation
    integer    A sequence number representing a specific generation of the desired state. Populated by the system. Read-only.
  metadata.labels.{*}
    string    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  metadata.name
    string    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.namespace
    string    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  metadata.ownerReferences.[N].apiVersion
    string    API version of the referent.
  metadata.ownerReferences.[N].blockOwnerDeletion
    boolean    If true, AND if the owner has the "foregroundDeletion" finalizer, then the owner cannot be deleted from the key-value store until this reference is removed. See https://kubernetes.io/docs/concepts/architecture/garbage-collection/#foreground-deletion for how the garbage collector interacts with this field and enforces the foreground deletion. Defaults to false. To set this field, a user needs "delete" permission of the owner, otherwise 422 (Unprocessable Entity) will be returned.
  metadata.ownerReferences.[N].controller
    boolean    If true, this reference points to the managing controller.
  metadata.ownerReferences.[N].kind
    string    Kind of the referent. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  metadata.ownerReferences.[N].name
    string    Name of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  metadata.ownerReferences.[N].uid
    string    UID of the referent. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  metadata.resourceVersion
    string    An opaque value that represents the internal version of this object that can be used by clients to determine when objects have changed. May be used for optimistic concurrency, change detection, and the watch operation on a resource or set of resources. Clients must treat these values as opaque and passed unmodified back to the server. They may only be valid for a particular resource or set of resources.
    
    Populated by the system. Read-only. Value must be treated as opaque by clients and . More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#concurrency-control-and-consistency
  metadata.selfLink
    string    Deprecated: selfLink is a legacy read-only field that is no longer populated by the system.
  metadata.uid
    string    UID is the unique in time and space value for this object. It is typically generated by the server on successful creation of a resource and is not allowed to change on PUT operations.
    
    Populated by the system. Read-only. More info: http://kubernetes.io/docs/user-guide/identifiers#uids
  spec.behavior.scaleDown.policies.[N].periodSeconds
    integer    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  spec.behavior.scaleDown.policies.[N].type
    string    Type is used to specify the scaling policy.
  spec.behavior.scaleDown.policies.[N].value
    integer    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  spec.behavior.scaleDown.selectPolicy
    string    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  spec.behavior.scaleDown.stabilizationWindowSeconds
    integer    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  spec.behavior.scaleUp.policies.[N].periodSeconds
    integer    PeriodSeconds specifies the window of time for which the policy should hold true. PeriodSeconds must be greater than zero and less than or equal to 1800 (30 min).
  spec.behavior.scaleUp.policies.[N].type
    string    Type is used to specify the scaling policy.
  spec.behavior.scaleUp.policies.[N].value
    integer    Value contains the amount of change which is permitted by the policy. It must be greater than zero
  spec.behavior.scaleUp.selectPolicy
    string    selectPolicy is used to specify which policy should be used. If not set, the default value Max is used.
  spec.behavior.scaleUp.stabilizationWindowSeconds
    integer    StabilizationWindowSeconds is the number of seconds for which past recommendations should be considered while scaling up or scaling down. StabilizationWindowSeconds must be greater than or equal to zero and less than or equal to 3600 (one hour). If not set, use the default values: - For scale up: 0 (i.e. no stabilization is done). - For scale down: 300 (i.e. the stabilization window is 300 seconds long).
  spec.maxReplicas
    integer    maxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up. It cannot be less that minReplicas.
  spec.metrics.[N].resource.name
    string    name is the name of the resource in question.
  spec.metrics.[N].resource.target.averageUtilization
    integer    averageUtilization is the target value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods. Currently only valid for Resource metric source type
  spec.metrics.[N].resource.target.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  spec.metrics.[N].resource.target.type
    string    type represents whether the metric type is Utilization, Value, or AverageValue
  spec.metrics.[N].resource.target.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  spec.metrics.[N].type
    string    type is the type of metric source.  CCI only support type "Resource" now.
  spec.minReplicas
    integer    minReplicas is the lower limit for the number of replicas to which the autoscaler can scale down.  It defaults to 1 pod.  minReplicas is allowed to be 0 if the alpha feature gate HPAScaleToZero is enabled and at least one Object or External metric is configured.  Scaling is active as long as at least one metric value is available.
  spec.scaleTargetRef.apiVersion
    string    API version of the referent
  spec.scaleTargetRef.kind
    string    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  spec.scaleTargetRef.name
    string    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.conditions.[N].message
    string    message is a human-readable explanation containing details about the transition
  status.conditions.[N].reason
    string    reason is the reason for the condition's last transition.
  status.conditions.[N].status
    string    status is the status of the condition (True, False, Unknown)
  status.conditions.[N].type
    string    type describes the current condition
  status.currentMetrics.[N].containerResource.container
    string    Container is the name of the container in the pods of the scaling target
  status.currentMetrics.[N].containerResource.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  status.currentMetrics.[N].containerResource.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].containerResource.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].containerResource.name
    string    Name is the name of the resource in question.
  status.currentMetrics.[N].external.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  status.currentMetrics.[N].external.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].external.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].external.metric.name
    string    name is the name of the given metric
  status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  status.currentMetrics.[N].external.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  status.currentMetrics.[N].external.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  status.currentMetrics.[N].object.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  status.currentMetrics.[N].object.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].object.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].object.describedObject.apiVersion
    string    API version of the referent
  status.currentMetrics.[N].object.describedObject.kind
    string    Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds"
  status.currentMetrics.[N].object.describedObject.name
    string    Name of the referent; More info: http://kubernetes.io/docs/user-guide/identifiers#names
  status.currentMetrics.[N].object.metric.name
    string    name is the name of the given metric
  status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  status.currentMetrics.[N].object.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  status.currentMetrics.[N].object.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  status.currentMetrics.[N].pods.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  status.currentMetrics.[N].pods.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].pods.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].pods.metric.name
    string    name is the name of the given metric
  status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  status.currentMetrics.[N].pods.metric.selector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  status.currentMetrics.[N].pods.metric.selector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  status.currentMetrics.[N].resource.current.averageUtilization
    integer    currentAverageUtilization is the current value of the average of the resource metric across all relevant pods, represented as a percentage of the requested value of the resource for the pods.
  status.currentMetrics.[N].resource.current.averageValue
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].resource.current.value
    string    Quantity is a fixed-point representation of a number. It provides convenient marshaling/unmarshaling in JSON and YAML, in addition to String() and AsInt64() accessors. More info: https://kubernetes.io/zh-cn/docs/reference/kubernetes-api/common-definitions/quantity/
  status.currentMetrics.[N].resource.name
    string    Name is the name of the resource in question.
  status.currentMetrics.[N].type
    string    type is the type of metric source.  It will be one of "ContainerResource", "External", "Object", "Pods" or "Resource", each corresponds to a matching field in the object. Note: "ContainerResource" type is available on when the feature-gate HPAContainerMetrics is enabled
  status.currentReplicas
    integer    currentReplicas is current number of replicas of pods managed by this autoscaler, as last seen by the autoscaler.
  status.desiredReplicas
    integer    desiredReplicas is the desired number of replicas of pods managed by this autoscaler, as last calculated by the autoscaler.
  status.lastScaleTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.observedGeneration
    integer    observedGeneration is the most recent generation observed by this autoscaler.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "cci/v2",
  "kind": "HorizontalPodAutoscaler",
  "metadata": {
    "annotations": {
      "tenant.cci.io/tenant-id": "08a2c8ef8d80d4152ff8c001d0281c03"
    },
    "creationTimestamp": "2025-03-15T04:59:47Z",
    "name": "test-hpa",
    "namespace": "auto-test-converged-namespace",
    "resourceVersion": "35690027",
    "uid": "53a01c80-e967-4353-aa4b-7d616da394cf"
  },
  "spec": {
    "maxReplicas": 15,
    "metrics": [
      {
        "resource": {
          "name": "memory",
          "target": {
            "averageUtilization": 50,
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
        "lastTransitionTime": "2025-03-15T05:00:02Z",
        "message": "recommended size matches current size",
        "reason": "ReadyForNewScale",
        "status": "True",
        "type": "AbleToScale"
      },
      {
        "lastTransitionTime": "2025-03-15T05:00:02Z",
        "message": "the HPA was able to successfully calculate a replica count from memory resource utilization (percentage of request)",
        "reason": "ValidMetricFound",
        "status": "True",
        "type": "ScalingActive"
      },
      {
        "lastTransitionTime": "2025-03-15T05:05:02Z",
        "message": "the desired replica count is less than the minimum replica count",
        "reason": "TooFewReplicas",
        "status": "True",
        "type": "ScalingLimited"
      }
    ],
    "currentMetrics": [
      {
        "resource": {
          "current": {
            "averageUtilization": 0,
            "averageValue": "1482752"
          },
          "name": "memory"
        },
        "type": "Resource"
      }
    ],
    "currentReplicas": 1,
    "desiredReplicas": 1
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "string",
  "kind": "string",
  "metadata": {
    "annotations": {
      "{*}": "string"
    },
    "creationTimestamp": "string",
    "deletionGracePeriodSeconds": 0,
    "deletionTimestamp": "string",
    "finalizers": [
      "string"
    ],
    "generateName": "string",
    "generation": 0,
    "labels": {
      "{*}": "string"
    },
    "name": "string",
    "namespace": "string",
    "ownerReferences": [
      {
        "apiVersion": "string",
        "blockOwnerDeletion": true,
        "controller": true,
        "kind": "string",
        "name": "string",
        "uid": "string"
      }
    ],
    "resourceVersion": "string",
    "selfLink": "string",
    "uid": "string"
  },
  "spec": {
    "behavior": {
      "scaleDown": {
        "policies": [
          {
            "periodSeconds": 0,
            "type": "string",
            "value": 0
          }
        ],
        "selectPolicy": "string",
        "stabilizationWindowSeconds": 0
      },
      "scaleUp": {
        "policies": [
          {
            "periodSeconds": 0,
            "type": "string",
            "value": 0
          }
        ],
        "selectPolicy": "string",
        "stabilizationWindowSeconds": 0
      }
    },
    "maxReplicas": 0,
    "metrics": [
      {
        "resource": {
          "name": "string",
          "target": {
            "averageUtilization": 0,
            "averageValue": "string",
            "type": "string",
            "value": "string"
          }
        },
        "type": "string"
      }
    ],
    "minReplicas": 0,
    "scaleTargetRef": {
      "apiVersion": "string",
      "kind": "string",
      "name": "string"
    }
  },
  "status": {
    "conditions": [
      {
        "lastTransitionTime": "string",
        "message": "string",
        "reason": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "currentMetrics": [
      {
        "containerResource": {
          "container": "string",
          "current": {
            "averageUtilization": 0,
            "averageValue": "string",
            "value": "string"
          },
          "name": "string"
        },
        "external": {
          "current": {
            "averageUtilization": 0,
            "averageValue": "string",
            "value": "string"
          },
          "metric": {
            "name": "string",
            "selector": {
              "matchExpressions": [
                {
                  "key": "string",
                  "operator": "string",
                  "values": [
                    "string"
                  ]
                }
              ],
              "matchLabels": {
                "{*}": "string"
              }
            }
          }
        },
        "object": {
          "current": {
            "averageUtilization": 0,
            "averageValue": "string",
            "value": "string"
          },
          "describedObject": {
            "apiVersion": "string",
            "kind": "string",
            "name": "string"
          },
          "metric": {
            "name": "string",
            "selector": {
              "matchExpressions": [
                {
                  "key": "string",
                  "operator": "string",
                  "values": [
                    "string"
                  ]
                }
              ],
              "matchLabels": {
                "{*}": "string"
              }
            }
          }
        },
        "pods": {
          "current": {
            "averageUtilization": 0,
            "averageValue": "string",
            "value": "string"
          },
          "metric": {
            "name": "string",
            "selector": {
              "matchExpressions": [
                {
                  "key": "string",
                  "operator": "string",
                  "values": [
                    "string"
                  ]
                }
              ],
              "matchLabels": {
                "{*}": "string"
              }
            }
          }
        },
        "resource": {
          "current": {
            "averageUtilization": 0,
            "averageValue": "string",
            "value": "string"
          },
          "name": "string"
        },
        "type": "string"
      }
    ],
    "currentReplicas": 0,
    "desiredReplicas": 0,
    "lastScaleTime": "string",
    "observedGeneration": 0
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
