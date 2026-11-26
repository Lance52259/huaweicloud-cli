# createNamespacedPod

This API is used to create a pod.

> The life cycle of a pod is short. In actual applications, you are advised to use Deployment to create applications to ensure high availability of applications.

Pod specifications in CCI are restricted. For details, see "CCI Instance Restrictions" in the Constraints and Restrictions (cci_03_0007.xml) page.

- Service: CCI (CCI)
- API Version: v2
- Request: `POST /apis/cci/v2/namespaces/{{namespace}}/pods`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --apiVersion
    optional    string    body    APIVersion defines the versioned schema of this representation of an object. Servers should convert recognized schemas to the latest internal value, and may reject unrecognized values. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources
  --kind
    optional    string    body    Kind is a string value representing the REST resource this object represents. Servers may infer this from the endpoint the client submits requests to. Cannot be updated. In CamelCase. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds
  --metadata.annotations.{*}
    optional    string    body    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. Here is the support annotations of CCI: [[CCI Pod Annotations](https://support.huaweicloud.com/usermanual-cci2/cci_01_0132.html)](tag:hws)[[CCI Pod Annotations](https://support.huaweicloud.com/intl/zh-cn/usermanual-cci2/cci_01_0132.html)](tag:hws_hk)[[CCI Pod Annotations](https://support.huaweicloud.com/eu/usermanual-cci2/cci_01_0132.html)](tag:hws_eu). More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
  --metadata.generateName
    optional    string    body    GenerateName is an optional prefix, used by the server, to generate a unique name ONLY IF the Name field has not been provided. If this field is used, the name returned to the client will be different than the name passed. This value will also be combined with a unique suffix. The provided value has the same validation rules as the Name field, and may be truncated by the length of the suffix required to make the value unique on the server.
    
    If this field is specified and the generated name exists, the server will return a 409.
    
    Applied only if Name is not specified. More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#idempotency
  --metadata.labels.{*}
    optional    string    body    Map of string keys and values that can be used to organize and categorize (scope and select) objects. May match selectors of replication controllers and services. More info: http://kubernetes.io/docs/user-guide/labels
  --metadata.name
    optional    string    body    Name must be unique within a namespace. Is required when creating resources, although some resources may allow a client to request the generation of an appropriate name automatically. Name is primarily intended for creation idempotence and configuration definition. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/identifiers#names
  --metadata.namespace
    optional    string    body    Namespace defines the space within which each name must be unique. An empty namespace is equivalent to the "default" namespace, but "default" is the canonical representation. Not all objects are required to be scoped to a namespace - the value of this field for those objects will be empty.
    
    Must be a DNS_LABEL. Cannot be updated. More info: http://kubernetes.io/docs/user-guide/namespaces
  --spec.activeDeadlineSeconds
    optional    integer    body    Optional duration in seconds the pod may be active on the node relative to StartTime before the system will actively try to mark it failed and kill associated containers. Value must be a positive integer. This field is not applicable for Pods managed by a Deployment.
  --spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    optional    string    body    The label key that the selector applies to. Only 'topology.kubernetes.io/zone', 'topology.kubernetes.io/region', 'failure-domain.beta.kubernetes.io/zone' and 'failure-domain.beta.kubernetes.io/region' are supported. If other keys are used, the affinity will be left empty
  --spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    optional    string    body    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
    
    Possible enum values:
     - `"DoesNotExist"`
     - `"Exists"`
     - `"Gt"`
     - `"In"`
     - `"Lt"`
     - `"NotIn"`
  --spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    optional    array<string>    body    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    optional    array<string>    body    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    optional    string    body    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  --spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    optional    integer    body    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    optional    string    body    key is the label key that the selector applies to.
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    optional    string    body    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    optional    string    body    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    optional    array<string>    body    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  --spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    optional    string    body    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  --spec.containers.[N].args.[N]
    optional    array<string>    body    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.containers.[N].command.[N]
    optional    array<string>    body    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.containers.[N].env.[N].name
    optional    string    body    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.containers.[N].env.[N].value
    optional    string    body    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  --spec.containers.[N].env.[N].valueFrom.configMapKeyRef.key
    optional    string    body    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.containers.[N].env.[N].valueFrom.configMapKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.containers.[N].env.[N].valueFrom.configMapKeyRef.optional
    optional    boolean    body    Specify whether the ConfigMap or its key must be defined
  --spec.containers.[N].env.[N].valueFrom.fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.containers.[N].env.[N].valueFrom.fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.containers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.containers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.containers.[N].env.[N].valueFrom.resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.containers.[N].env.[N].valueFrom.secretKeyRef.key
    optional    string    body    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.containers.[N].env.[N].valueFrom.secretKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.containers.[N].env.[N].valueFrom.secretKeyRef.optional
    optional    boolean    body    Specify whether the Secret or its key must be defined
  --spec.containers.[N].envFrom.[N].configMapRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.containers.[N].envFrom.[N].configMapRef.optional
    optional    boolean    body    Specify whether the ConfigMap must be defined
  --spec.containers.[N].envFrom.[N].prefix
    optional    string    body    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.containers.[N].envFrom.[N].secretRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.containers.[N].envFrom.[N].secretRef.optional
    optional    boolean    body    Specify whether the Secret must be defined
  --spec.containers.[N].image
    optional    string    body    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  --spec.containers.[N].lifecycle.postStart.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.containers.[N].lifecycle.postStart.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.containers.[N].lifecycle.postStart.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.containers.[N].lifecycle.postStart.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].lifecycle.postStart.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.containers.[N].lifecycle.preStop.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.containers.[N].lifecycle.preStop.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.containers.[N].lifecycle.preStop.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.containers.[N].lifecycle.preStop.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].lifecycle.preStop.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.containers.[N].livenessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.containers.[N].livenessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.containers.[N].livenessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.containers.[N].livenessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.containers.[N].livenessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].livenessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.containers.[N].livenessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].livenessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.containers.[N].livenessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.containers.[N].livenessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.containers.[N].livenessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].livenessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].name
    optional    string    body    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  --spec.containers.[N].ports.[N].containerPort
    optional    integer    body    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  --spec.containers.[N].ports.[N].name
    optional    string    body    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  --spec.containers.[N].ports.[N].protocol
    optional    string    body    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  --spec.containers.[N].readinessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.containers.[N].readinessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.containers.[N].readinessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.containers.[N].readinessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.containers.[N].readinessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].readinessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.containers.[N].readinessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].readinessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.containers.[N].readinessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.containers.[N].readinessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.containers.[N].readinessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].readinessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].resources.limits.{*}
    optional    string    body    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.containers.[N].resources.requests.{*}
    optional    string    body    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.containers.[N].restartPolicy
    optional    string    body    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  --spec.containers.[N].startupProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.containers.[N].startupProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.containers.[N].startupProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.containers.[N].startupProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.containers.[N].startupProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].startupProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.containers.[N].startupProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].startupProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.containers.[N].startupProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.containers.[N].startupProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.containers.[N].startupProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.containers.[N].startupProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.containers.[N].stdin
    optional    boolean    body    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  --spec.containers.[N].terminationMessagePath
    optional    string    body    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  --spec.containers.[N].terminationMessagePolicy
    optional    string    body    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  --spec.containers.[N].tty
    optional    boolean    body    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  --spec.containers.[N].volumeMounts.[N].extendPathMode
    optional    string    body    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  --spec.containers.[N].volumeMounts.[N].mountPath
    optional    string    body    Path within the container at which the volume should be mounted.
  --spec.containers.[N].volumeMounts.[N].name
    optional    string    body    This must match the Name of a Volume.
  --spec.containers.[N].volumeMounts.[N].readOnly
    optional    boolean    body    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  --spec.containers.[N].volumeMounts.[N].subPath
    optional    string    body    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  --spec.containers.[N].volumeMounts.[N].subPathExpr
    optional    string    body    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  --spec.containers.[N].workingDir
    optional    string    body    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  --spec.dnsConfig.nameservers.[N]
    optional    array<string>    body    A list of DNS name server IP addresses and the max length of the list is 3. This will be appended to the base nameservers generated from DNSPolicy. Duplicated nameservers will be removed and total number of nameservers cannot exceed three, if exceeds, the extra part will be discarded and an event alarm will be reported.
  --spec.dnsConfig.options.[N].name
    optional    string    body    Name is this DNS resolver option's name. Required.
  --spec.dnsConfig.options.[N].value
    optional    string    body    Value is this DNS resolver option's value.
  --spec.dnsConfig.searches.[N]
    optional    array<string>    body    A list of DNS search domains for host-name lookup. The max length of the list is 3. Unless ExpandDNSConfig is enabled, the max length is 32. This will be appended to the base search paths generated from DNSPolicy. Duplicated search paths will be removed.
  --spec.dnsPolicy
    optional    string    body    Set DNS policy for the pod. Valid values are 'Default' or 'None'. DNS parameters given in DNSConfig will be merged with the policy selected with DNSPolicy. Possible enum values:
     - `"Default"` indicates that the pod should use the default (as determined by kubelet) DNS settings.
     - `"None"` indicates that the pod should use empty DNS settings. DNS parameters such as nameservers and search paths should be defined via DNSConfig.
  --spec.extraEphemeralStorage.sizeInGiB
    optional    integer    body    The size of the ephemeralStorage volume in gibibytes (GiB).
  --spec.hostAliases.[N].hostnames.[N]
    optional    array<string>    body    Hostnames for the above IP address.
  --spec.hostAliases.[N].ip
    optional    string    body    IP address of the host file entry.
  --spec.hostname
    optional    string    body    Specifies the hostname of the Pod If not specified, the pod's hostname will be set to a system-defined value. Generally, the DNS_LABLE definition in RFC 1123 must be met. In burst scenarios, the DNS_SUBDOMAIN definition with a maximum length of 63 characters must be met. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.imagePullSecrets.[N].name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.initContainers.[N].args.[N]
    optional    array<string>    body    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.initContainers.[N].command.[N]
    optional    array<string>    body    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  --spec.initContainers.[N].env.[N].name
    optional    string    body    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.initContainers.[N].env.[N].value
    optional    string    body    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  --spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    optional    string    body    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    optional    boolean    body    Specify whether the ConfigMap or its key must be defined
  --spec.initContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.initContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.key
    optional    string    body    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  --spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    optional    boolean    body    Specify whether the Secret or its key must be defined
  --spec.initContainers.[N].envFrom.[N].configMapRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.initContainers.[N].envFrom.[N].configMapRef.optional
    optional    boolean    body    Specify whether the ConfigMap must be defined
  --spec.initContainers.[N].envFrom.[N].prefix
    optional    string    body    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  --spec.initContainers.[N].envFrom.[N].secretRef.name
    optional    string    body    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.initContainers.[N].envFrom.[N].secretRef.optional
    optional    boolean    body    Specify whether the Secret must be defined
  --spec.initContainers.[N].image
    optional    string    body    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  --spec.initContainers.[N].lifecycle.postStart.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.initContainers.[N].lifecycle.postStart.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.initContainers.[N].lifecycle.postStart.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.initContainers.[N].lifecycle.postStart.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].lifecycle.postStart.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.initContainers.[N].lifecycle.preStop.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.initContainers.[N].lifecycle.preStop.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.initContainers.[N].lifecycle.preStop.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.initContainers.[N].lifecycle.preStop.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].lifecycle.preStop.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.initContainers.[N].livenessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.initContainers.[N].livenessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.initContainers.[N].livenessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.initContainers.[N].livenessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.initContainers.[N].livenessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].livenessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.initContainers.[N].livenessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].livenessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.initContainers.[N].livenessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.initContainers.[N].livenessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.initContainers.[N].livenessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].livenessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].name
    optional    string    body    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  --spec.initContainers.[N].ports.[N].containerPort
    optional    integer    body    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  --spec.initContainers.[N].ports.[N].name
    optional    string    body    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  --spec.initContainers.[N].ports.[N].protocol
    optional    string    body    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  --spec.initContainers.[N].readinessProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.initContainers.[N].readinessProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.initContainers.[N].readinessProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.initContainers.[N].readinessProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.initContainers.[N].readinessProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].readinessProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.initContainers.[N].readinessProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].readinessProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.initContainers.[N].readinessProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.initContainers.[N].readinessProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.initContainers.[N].readinessProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].readinessProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].resources.limits.{*}
    optional    string    body    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.initContainers.[N].resources.requests.{*}
    optional    string    body    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  --spec.initContainers.[N].restartPolicy
    optional    string    body    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  --spec.initContainers.[N].startupProbe.exec.command.[N]
    optional    array<string>    body    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  --spec.initContainers.[N].startupProbe.failureThreshold
    optional    integer    body    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  --spec.initContainers.[N].startupProbe.httpGet.host
    optional    string    body    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  --spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    optional    string    body    The header field name
  --spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    optional    string    body    The header field value
  --spec.initContainers.[N].startupProbe.httpGet.path
    optional    string    body    Path to access on the HTTP server.
  --spec.initContainers.[N].startupProbe.httpGet.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].startupProbe.httpGet.scheme
    optional    string    body    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  --spec.initContainers.[N].startupProbe.initialDelaySeconds
    optional    integer    body    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].startupProbe.periodSeconds
    optional    integer    body    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  --spec.initContainers.[N].startupProbe.successThreshold
    optional    integer    body    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  --spec.initContainers.[N].startupProbe.tcpSocket.host
    optional    string    body    Optional: Host name to connect to, defaults to the pod IP.
  --spec.initContainers.[N].startupProbe.tcpSocket.port
    optional    string    body    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  --spec.initContainers.[N].startupProbe.timeoutSeconds
    optional    integer    body    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  --spec.initContainers.[N].stdin
    optional    boolean    body    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  --spec.initContainers.[N].terminationMessagePath
    optional    string    body    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  --spec.initContainers.[N].terminationMessagePolicy
    optional    string    body    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  --spec.initContainers.[N].tty
    optional    boolean    body    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  --spec.initContainers.[N].volumeMounts.[N].extendPathMode
    optional    string    body    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  --spec.initContainers.[N].volumeMounts.[N].mountPath
    optional    string    body    Path within the container at which the volume should be mounted.
  --spec.initContainers.[N].volumeMounts.[N].name
    optional    string    body    This must match the Name of a Volume.
  --spec.initContainers.[N].volumeMounts.[N].readOnly
    optional    boolean    body    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  --spec.initContainers.[N].volumeMounts.[N].subPath
    optional    string    body    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  --spec.initContainers.[N].volumeMounts.[N].subPathExpr
    optional    string    body    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  --spec.initContainers.[N].workingDir
    optional    string    body    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  --spec.restartPolicy
    optional    string    body    Restart policy for all containers within the pod. One of Always, OnFailure, Never. Default to Always. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy
    
    Possible enum values:
     - `"Always"`
     - `"Never"`
     - `"OnFailure"`
  --spec.setHostnameAsFQDN
    optional    boolean    body    If true the pod's hostname will be configured as the pod's FQDN, rather than the leaf name (the default). In Linux containers, this means setting the FQDN in the hostname field of the kernel (the nodename field of struct utsname). In Windows containers, this means setting the registry value of hostname for the registry key HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
  --spec.shareProcessNamespace
    optional    boolean    body    Share a single process namespace between all of the containers in a pod. When this is set containers will be able to view and signal processes from other containers in the same pod, and the first process in each container will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both be set. Optional: Default to false.
  --spec.terminationGracePeriodSeconds
    optional    integer    body    Optional duration in seconds the pod needs to terminate gracefully. May be decreased in delete request. Value must be non-negative integer. The value zero indicates stop immediately via the kill signal (no opportunity to shut down). If this value is nil, the default grace period will be used instead. The grace period is the duration in seconds after the processes running in the pod are sent a termination signal and the time when the processes are forcibly halted with a kill signal. Set this value longer than the expected cleanup time for your process. Defaults to 30 seconds.
  --spec.volumes.[N].configMap.defaultMode
    optional    integer    body    defaultMode is optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].configMap.items.[N].key
    optional    string    body    key is the key to project.
  --spec.volumes.[N].configMap.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].configMap.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.volumes.[N].configMap.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.volumes.[N].configMap.optional
    optional    boolean    body    optional specify whether the ConfigMap or its keys must be defined
  --spec.volumes.[N].downwardAPI.defaultMode
    optional    integer    body    Optional: mode bits to use on created files by default. Must be a Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].downwardAPI.items.[N].fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.volumes.[N].downwardAPI.items.[N].fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.volumes.[N].downwardAPI.items.[N].mode
    optional    integer    body    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].downwardAPI.items.[N].path
    optional    string    body    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  --spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.volumes.[N].emptyDir.medium
    optional    string    body    medium represents what type of storage medium should back this directory. The default is "" which means to use the node's default medium. Must be an empty string (default) or Memory. More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir
  --spec.volumes.[N].emptyDir.sizeLimit
    optional    string    body    sizeLimit is the total amount of local storage required for this EmptyDir volume. The size limit is also applicable for memory medium. The maximum usage on memory medium EmptyDir would be the minimum value between the SizeLimit specified here and the sum of memory limits of all containers in a pod. The default is nil which means that the limit is undefined. It takes effect only when medium is memory. More info: https://kubernetes.io/docs/concepts/storage/volumes/#emptydir
  --spec.volumes.[N].name
    optional    string    body    name of the volume. Must be a DNS_LABEL and unique within the pod. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.volumes.[N].persistentVolumeClaim.claimName
    optional    string    body    claimName is the name of a PersistentVolumeClaim in the same namespace as the pod using this volume. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
  --spec.volumes.[N].persistentVolumeClaim.readOnly
    optional    boolean    body    readOnly Will force the ReadOnly setting in VolumeMounts. Default false.
  --spec.volumes.[N].projected.defaultMode
    optional    integer    body    defaultMode are the mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].projected.sources.[N].configMap.items.[N].key
    optional    string    body    key is the key to project.
  --spec.volumes.[N].projected.sources.[N].configMap.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].projected.sources.[N].configMap.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.volumes.[N].projected.sources.[N].configMap.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.volumes.[N].projected.sources.[N].configMap.optional
    optional    boolean    body    optional specify whether the ConfigMap or its keys must be defined
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.apiVersion
    optional    string    body    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.fieldPath
    optional    string    body    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].mode
    optional    integer    body    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].path
    optional    string    body    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    optional    string    body    Container name: required for volumes, optional for env vars
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    optional    string    body    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  --spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.resource
    optional    string    body    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  --spec.volumes.[N].projected.sources.[N].secret.items.[N].key
    optional    string    body    key is the key to project.
  --spec.volumes.[N].projected.sources.[N].secret.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].projected.sources.[N].secret.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.volumes.[N].projected.sources.[N].secret.name
    optional    string    body    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  --spec.volumes.[N].projected.sources.[N].secret.optional
    optional    boolean    body    optional field specify whether the Secret or its key must be defined
  --spec.volumes.[N].secret.defaultMode
    optional    integer    body    defaultMode is Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].secret.items.[N].key
    optional    string    body    key is the key to project.
  --spec.volumes.[N].secret.items.[N].mode
    optional    integer    body    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  --spec.volumes.[N].secret.items.[N].path
    optional    string    body    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  --spec.volumes.[N].secret.optional
    optional    boolean    body    optional field specify whether the Secret or its keys must be defined
  --spec.volumes.[N].secret.secretName
    optional    string    body    secretName is the name of the secret in the pod's namespace to use. More info: https://kubernetes.io/docs/concepts/storage/volumes#secret
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI createNamespacedPod/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI createNamespacedPod/v2 --skeleton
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
      "generateName": "string",
      "labels": {
        "{*}": "value"
      },
      "name": "string",
      "namespace": "string"
    },
    "spec": {
      "activeDeadlineSeconds": 0,
      "affinity": {
        "nodeAffinity": {
          "requiredDuringSchedulingIgnoredDuringExecution": {
            "nodeSelectorTerms": [
              {
                "matchExpressions": [
                  {
                    "key": "string",
                    "operator": "DoesNotExist",
                    "values": [
                      {}
                    ]
                  }
                ]
              }
            ]
          }
        },
        "podAntiAffinity": {
          "preferredDuringSchedulingIgnoredDuringExecution": [
            {
              "podAffinityTerm": {
                "labelSelector": {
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
                },
                "namespaces": [
                  {}
                ],
                "topologyKey": "string"
              },
              "weight": 0
            }
          ],
          "requiredDuringSchedulingIgnoredDuringExecution": [
            {
              "labelSelector": {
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
              },
              "namespaces": [
                {}
              ],
              "topologyKey": "string"
            }
          ]
        }
      },
      "containers": [
        {
          "args": [
            {}
          ],
          "command": [
            {}
          ],
          "env": [
            {
              "name": "string",
              "value": "string",
              "valueFrom": {
                "configMapKeyRef": {
                  "key": "string",
                  "name": "string",
                  "optional": true
                },
                "fieldRef": {
                  "apiVersion": "string",
                  "fieldPath": "string"
                },
                "resourceFieldRef": {
                  "containerName": "string",
                  "divisor": "string",
                  "resource": "string"
                },
                "secretKeyRef": {
                  "key": "string",
                  "name": "string",
                  "optional": true
                }
              }
            }
          ],
          "envFrom": [
            {
              "configMapRef": {
                "name": "string",
                "optional": true
              },
              "prefix": "string",
              "secretRef": {
                "name": "string",
                "optional": true
              }
            }
          ],
          "image": "string",
          "lifecycle": {
            "postStart": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              }
            },
            "preStop": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              }
            }
          },
          "livenessProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "name": "string",
          "ports": [
            {
              "containerPort": 0,
              "name": "string",
              "protocol": "SCTP"
            }
          ],
          "readinessProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "resources": {
            "limits": {
              "{*}": "value"
            },
            "requests": {
              "{*}": "value"
            }
          },
          "restartPolicy": "string",
          "startupProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "stdin": true,
          "terminationMessagePath": "string",
          "terminationMessagePolicy": "FallbackToLogsOnError",
          "tty": true,
          "volumeMounts": [
            {
              "extendPathMode": "string",
              "mountPath": "string",
              "name": "string",
              "readOnly": true,
              "subPath": "string",
              "subPathExpr": "string"
            }
          ],
          "workingDir": "string"
        }
      ],
      "dnsConfig": {
        "nameservers": [
          {}
        ],
        "options": [
          {
            "name": "string",
            "value": "string"
          }
        ],
        "searches": [
          {}
        ]
      },
      "dnsPolicy": "Default",
      "extraEphemeralStorage": {
        "sizeInGiB": 0
      },
      "hostAliases": [
        {
          "hostnames": [
            {}
          ],
          "ip": "string"
        }
      ],
      "hostname": "string",
      "imagePullSecrets": [
        {
          "name": "string"
        }
      ],
      "initContainers": [
        {
          "args": [
            {}
          ],
          "command": [
            {}
          ],
          "env": [
            {
              "name": "string",
              "value": "string",
              "valueFrom": {
                "configMapKeyRef": {
                  "key": "string",
                  "name": "string",
                  "optional": true
                },
                "fieldRef": {
                  "apiVersion": "string",
                  "fieldPath": "string"
                },
                "resourceFieldRef": {
                  "containerName": "string",
                  "divisor": "string",
                  "resource": "string"
                },
                "secretKeyRef": {
                  "key": "string",
                  "name": "string",
                  "optional": true
                }
              }
            }
          ],
          "envFrom": [
            {
              "configMapRef": {
                "name": "string",
                "optional": true
              },
              "prefix": "string",
              "secretRef": {
                "name": "string",
                "optional": true
              }
            }
          ],
          "image": "string",
          "lifecycle": {
            "postStart": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              }
            },
            "preStop": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "httpGet": {
                "host": "string",
                "httpHeaders": [
                  {
                    "name": "string",
                    "value": "string"
                  }
                ],
                "path": "string",
                "port": "string",
                "scheme": "HTTP"
              }
            }
          },
          "livenessProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "name": "string",
          "ports": [
            {
              "containerPort": 0,
              "name": "string",
              "protocol": "SCTP"
            }
          ],
          "readinessProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "resources": {
            "limits": {
              "{*}": "value"
            },
            "requests": {
              "{*}": "value"
            }
          },
          "restartPolicy": "string",
          "startupProbe": {
            "exec": {
              "command": [
                {}
              ]
            },
            "failureThreshold": 0,
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            },
            "initialDelaySeconds": 0,
            "periodSeconds": 0,
            "successThreshold": 0,
            "tcpSocket": {
              "host": "string",
              "port": "string"
            },
            "timeoutSeconds": 0
          },
          "stdin": true,
          "terminationMessagePath": "string",
          "terminationMessagePolicy": "FallbackToLogsOnError",
          "tty": true,
          "volumeMounts": [
            {
              "extendPathMode": "string",
              "mountPath": "string",
              "name": "string",
              "readOnly": true,
              "subPath": "string",
              "subPathExpr": "string"
            }
          ],
          "workingDir": "string"
        }
      ],
      "restartPolicy": "Always",
      "setHostnameAsFQDN": true,
      "shareProcessNamespace": true,
      "terminationGracePeriodSeconds": 0,
      "volumes": [
        {
          "configMap": {
            "defaultMode": 0,
            "items": [
              {
                "key": "string",
                "mode": 0,
                "path": "string"
              }
            ],
            "name": "string",
            "optional": true
          },
          "downwardAPI": {
            "defaultMode": 0,
            "items": [
              {
                "fieldRef": {
                  "apiVersion": "string",
                  "fieldPath": "string"
                },
                "mode": 0,
                "path": "string",
                "resourceFieldRef": {
                  "containerName": "string",
                  "divisor": "string",
                  "resource": "string"
                }
              }
            ]
          },
          "emptyDir": {
            "medium": "string",
            "sizeLimit": "string"
          },
          "name": "string",
          "persistentVolumeClaim": {
            "claimName": "string",
            "readOnly": true
          },
          "projected": {
            "defaultMode": 0,
            "sources": [
              {
                "configMap": {
                  "items": [
                    {
                      "key": "string",
                      "mode": 0,
                      "path": "string"
                    }
                  ],
                  "name": "string",
                  "optional": true
                },
                "downwardAPI": {
                  "items": [
                    {
                      "fieldRef": {
                        "apiVersion": "string",
                        "fieldPath": "string"
                      },
                      "mode": 0,
                      "path": "string",
                      "resourceFieldRef": {
                        "containerName": "string",
                        "divisor": "string",
                        "resource": "string"
                      }
                    }
                  ]
                },
                "secret": {
                  "items": [
                    {
                      "key": "string",
                      "mode": 0,
                      "path": "string"
                    }
                  ],
                  "name": "string",
                  "optional": true
                }
              }
            ]
          },
          "secret": {
            "defaultMode": 0,
            "items": [
              {
                "key": "string",
                "mode": 0,
                "path": "string"
              }
            ],
            "optional": true,
            "secretName": "string"
          }
        }
      ]
    }
  },
  "path": {
    "namespace": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI createNamespacedPod/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Annotations is an unstructured key value map stored with a resource that may be set by external tools to store and retrieve arbitrary metadata. They are not queryable and should be preserved when modifying objects. Here is the support annotations of CCI: [[CCI Pod Annotations](https://support.huaweicloud.com/usermanual-cci2/cci_01_0132.html)](tag:hws)[[CCI Pod Annotations](https://support.huaweicloud.com/intl/zh-cn/usermanual-cci2/cci_01_0132.html)](tag:hws_hk)[[CCI Pod Annotations](https://support.huaweicloud.com/eu/usermanual-cci2/cci_01_0132.html)](tag:hws_eu). More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/annotations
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
  spec.activeDeadlineSeconds
    integer    Optional duration in seconds the pod may be active on the node relative to StartTime before the system will actively try to mark it failed and kill associated containers. Value must be a positive integer. This field is not applicable for Pods managed by a Deployment.
  spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    string    The label key that the selector applies to. Only 'topology.kubernetes.io/zone', 'topology.kubernetes.io/region', 'failure-domain.beta.kubernetes.io/zone' and 'failure-domain.beta.kubernetes.io/region' are supported. If other keys are used, the affinity will be left empty
  spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    string    Represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists, DoesNotExist. Gt, and Lt.
    
    Possible enum values:
     - `"DoesNotExist"`
     - `"Exists"`
     - `"Gt"`
     - `"In"`
     - `"Lt"`
     - `"NotIn"`
  spec.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    array<string>    An array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. If the operator is Gt or Lt, the values array must have a single element, which will be interpreted as an integer. This array is replaced during a strategic merge patch.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  spec.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    weight associated with matching the corresponding podAffinityTerm, in the range 1-100.
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    key is the label key that the selector applies to.
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    operator represents a key's relationship to a set of values. Valid operators are In, NotIn, Exists and DoesNotExist.
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    values is an array of string values. If the operator is In or NotIn, the values array must be non-empty. If the operator is Exists or DoesNotExist, the values array must be empty. This array is replaced during a strategic merge patch.
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    matchLabels is a map of {key,value} pairs. A single {key,value} in the matchLabels map is equivalent to an element of matchExpressions, whose key field is "key", the operator is "In", and the values array contains only "value". The requirements are ANDed.
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    namespaces specifies a static list of namespace names that the term applies to. The term is applied to the union of the namespaces listed in this field and the ones selected by namespaceSelector. null or empty namespaces list and null namespaceSelector means "this pod's namespace".
  spec.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    This pod should be co-located (affinity) or not co-located (anti-affinity) with the pods matching the labelSelector in the specified namespaces, where co-located is defined as running on a node whose value of the label with key topologyKey matches that of any node on which any of the selected pods is running. Empty topologyKey is not allowed.
  spec.containers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.containers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.containers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.containers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  spec.containers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.containers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.containers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  spec.containers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.containers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.containers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.containers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.containers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.containers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.containers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.containers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  spec.containers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.containers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  spec.containers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.containers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.containers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  spec.containers.[N].image
    string    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  spec.containers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.containers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.containers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.containers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  spec.containers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.containers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.containers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.containers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.containers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  spec.containers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.containers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.containers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.containers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.containers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.containers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.containers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.containers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.containers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.containers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.containers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  spec.containers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  spec.containers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  spec.containers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  spec.containers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.containers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.containers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.containers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.containers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.containers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.containers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.containers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.containers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.containers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.containers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.containers.[N].restartPolicy
    string    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  spec.containers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.containers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.containers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.containers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.containers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.containers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.containers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.containers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.containers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.containers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.containers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.containers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  spec.containers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  spec.containers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  spec.containers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  spec.containers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  spec.containers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.
  spec.containers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  spec.containers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  spec.containers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  spec.containers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  spec.containers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  spec.dnsConfig.nameservers.[N]
    array<string>    A list of DNS name server IP addresses and the max length of the list is 3. This will be appended to the base nameservers generated from DNSPolicy. Duplicated nameservers will be removed and total number of nameservers cannot exceed three, if exceeds, the extra part will be discarded and an event alarm will be reported.
  spec.dnsConfig.options.[N].name
    string    Name is this DNS resolver option's name. Required.
  spec.dnsConfig.options.[N].value
    string    Value is this DNS resolver option's value.
  spec.dnsConfig.searches.[N]
    array<string>    A list of DNS search domains for host-name lookup. The max length of the list is 3. Unless ExpandDNSConfig is enabled, the max length is 32. This will be appended to the base search paths generated from DNSPolicy. Duplicated search paths will be removed.
  spec.dnsPolicy
    string    Set DNS policy for the pod. Valid values are 'Default' or 'None'. DNS parameters given in DNSConfig will be merged with the policy selected with DNSPolicy. Possible enum values:
     - `"Default"` indicates that the pod should use the default (as determined by kubelet) DNS settings.
     - `"None"` indicates that the pod should use empty DNS settings. DNS parameters such as nameservers and search paths should be defined via DNSConfig.
  spec.extraEphemeralStorage.sizeInGiB
    integer    The size of the ephemeralStorage volume in gibibytes (GiB).
  spec.hostAliases.[N].hostnames.[N]
    array<string>    Hostnames for the above IP address.
  spec.hostAliases.[N].ip
    string    IP address of the host file entry.
  spec.hostname
    string    Specifies the hostname of the Pod If not specified, the pod's hostname will be set to a system-defined value. Generally, the DNS_LABLE definition in RFC 1123 must be met. In burst scenarios, the DNS_SUBDOMAIN definition with a maximum length of 63 characters must be met. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.imagePullSecrets.[N].name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.initContainers.[N].args.[N]
    array<string>    Arguments to the entrypoint. The container image's CMD is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.initContainers.[N].command.[N]
    array<string>    Entrypoint array. Not executed within a shell. The container image's ENTRYPOINT is used if this is not provided. Variable references $(VAR_NAME) are expanded using the container's environment. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Cannot be updated. More info: https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#running-a-command-in-a-shell
  spec.initContainers.[N].env.[N].name
    string    Name of the environment variable. Must be a C_IDENTIFIER. If the name is duplicated, the later value will overwrite the earlier value. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.initContainers.[N].env.[N].value
    string    Variable references $(VAR_NAME) are expanded using the previously defined environment variables in the container and any service environment variables. If a variable cannot be resolved, the reference in the input string will be unchanged. Double $$ are reduced to a single $, which allows for escaping the $(VAR_NAME) syntax: i.e. "$$(VAR_NAME)" will produce the string literal "$(VAR_NAME)". Escaped references will never be expanded, regardless of whether the variable exists or not. Defaults to "".
  spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.key
    string    The key to select. A valid config key must consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.initContainers.[N].env.[N].valueFrom.configMapKeyRef.optional
    boolean    Specify whether the ConfigMap or its key must be defined
  spec.initContainers.[N].env.[N].valueFrom.fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.initContainers.[N].env.[N].valueFrom.fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.initContainers.[N].env.[N].valueFrom.resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.key
    string    The key of the secret to select from.  Must be a valid secret key which consist of alphanumeric characters, '-', '_' or '.', and length cannot exceed 253
  spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.initContainers.[N].env.[N].valueFrom.secretKeyRef.optional
    boolean    Specify whether the Secret or its key must be defined
  spec.initContainers.[N].envFrom.[N].configMapRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.initContainers.[N].envFrom.[N].configMapRef.optional
    boolean    Specify whether the ConfigMap must be defined
  spec.initContainers.[N].envFrom.[N].prefix
    string    An optional identifier to prepend to each key in the ConfigMap or Secret. Must be a C_IDENTIFIER. A valid environment variable name must consist of alphabetic characters, digits, '_', '-', or '.', and must not start with a digit
  spec.initContainers.[N].envFrom.[N].secretRef.name
    string    Name of the referent. Complies with the definition of DNS_SUBDOMAIN in RFC 1123. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.initContainers.[N].envFrom.[N].secretRef.optional
    boolean    Specify whether the Secret must be defined
  spec.initContainers.[N].image
    string    Container image name. More info: https://kubernetes.io/docs/concepts/containers/images This field is optional to allow higher level config management to default or override container images in workload controllers like Deployments and StatefulSets.
  spec.initContainers.[N].lifecycle.postStart.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.initContainers.[N].lifecycle.postStart.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.initContainers.[N].lifecycle.postStart.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.initContainers.[N].lifecycle.postStart.httpGet.path
    string    Path to access on the HTTP server.
  spec.initContainers.[N].lifecycle.postStart.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].lifecycle.postStart.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.initContainers.[N].lifecycle.preStop.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.initContainers.[N].lifecycle.preStop.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.initContainers.[N].lifecycle.preStop.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.initContainers.[N].lifecycle.preStop.httpGet.path
    string    Path to access on the HTTP server.
  spec.initContainers.[N].lifecycle.preStop.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].lifecycle.preStop.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.initContainers.[N].livenessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.initContainers.[N].livenessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.initContainers.[N].livenessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.initContainers.[N].livenessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.initContainers.[N].livenessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.initContainers.[N].livenessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].livenessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.initContainers.[N].livenessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].livenessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.initContainers.[N].livenessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.initContainers.[N].livenessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.initContainers.[N].livenessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].livenessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].name
    string    Name of the container specified as a DNS_LABEL. Each container in a pod must have a unique name (DNS_LABEL). Cannot be updated.
  spec.initContainers.[N].ports.[N].containerPort
    integer    Number of port to expose on the pod's IP address. This must be a valid port number, 0 < x < 65536.
  spec.initContainers.[N].ports.[N].name
    string    If specified, this must be an IANA_SVC_NAME and unique within the pod. Each named port in a pod must have a unique name. Name for the port that can be referred to by services. Complies with RFC 6335 standards. More info: https://github.com/kubernetes/design-proposals-archive/blob/main/architecture/identifiers.md
  spec.initContainers.[N].ports.[N].protocol
    string    Protocol for port. Must be UDP, TCP, or SCTP. Defaults to "TCP".
    
    Possible enum values:
     - `"SCTP"` is the SCTP protocol.
     - `"TCP"` is the TCP protocol.
     - `"UDP"` is the UDP protocol.
  spec.initContainers.[N].readinessProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.initContainers.[N].readinessProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.initContainers.[N].readinessProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.initContainers.[N].readinessProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.initContainers.[N].readinessProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.initContainers.[N].readinessProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].readinessProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.initContainers.[N].readinessProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].readinessProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.initContainers.[N].readinessProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.initContainers.[N].readinessProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.initContainers.[N].readinessProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].readinessProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].resources.limits.{*}
    string    Limits describes the maximum amount of compute resources allowed. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.initContainers.[N].resources.requests.{*}
    string    Requests describes the minimum amount of compute resources required. If Requests is omitted for a container, it defaults to Limits if that is explicitly specified, otherwise to an implementation-defined value. More info: https://kubernetes.io/docs/concepts/configuration/manage-resources-containers/
  spec.initContainers.[N].restartPolicy
    string    RestartPolicy defines the restart behavior of individual containers in a pod. This field may only be set for init containers, and the only allowed value is "Always". For non-init containers or when this field is not specified, the restart behavior is defined by the Pod's restart policy and the container type. Setting the RestartPolicy as "Always" for the init container will have the following effect: this init container will be continually restarted on exit until all regular containers have terminated. Once all regular containers have completed, all init containers with restartPolicy "Always" will be shut down. This lifecycle differs from normal init containers and is often referred to as a "sidecar" container. Although this init container still starts in the init container sequence, it does not wait for the container to complete before proceeding to the next init container. Instead, the next init container starts immediately after this init container is started, or after any startupProbe has successfully completed.
  spec.initContainers.[N].startupProbe.exec.command.[N]
    array<string>    Command is the command line to execute inside the container, the working directory for the command  is root ('/') in the container's filesystem. The command is simply exec'd, it is not run inside a shell, so traditional shell instructions ('|', etc) won't work. To use a shell, you need to explicitly call out to that shell. Exit status of 0 is treated as live/healthy and non-zero is unhealthy.
  spec.initContainers.[N].startupProbe.failureThreshold
    integer    Minimum consecutive failures for the probe to be considered failed after having succeeded. Defaults to 3. Minimum value is 1.
  spec.initContainers.[N].startupProbe.httpGet.host
    string    Host name to connect to, defaults to the pod IP. You probably want to set "Host" in httpHeaders instead.
  spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].name
    string    The header field name
  spec.initContainers.[N].startupProbe.httpGet.httpHeaders.[N].value
    string    The header field value
  spec.initContainers.[N].startupProbe.httpGet.path
    string    Path to access on the HTTP server.
  spec.initContainers.[N].startupProbe.httpGet.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].startupProbe.httpGet.scheme
    string    Scheme to use for connecting to the host. Defaults to HTTP.
    
    Possible enum values:
     - `"HTTP"` means that the scheme used will be http://
     - `"HTTPS"` means that the scheme used will be https://
  spec.initContainers.[N].startupProbe.initialDelaySeconds
    integer    Number of seconds after the container has started before liveness probes are initiated. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].startupProbe.periodSeconds
    integer    How often (in seconds) to perform the probe. Default to 10 seconds. Minimum value is 1.
  spec.initContainers.[N].startupProbe.successThreshold
    integer    Minimum consecutive successes for the probe to be considered successful after having failed. Defaults to 1. Must be 1 for liveness and startup. Minimum value is 1.
  spec.initContainers.[N].startupProbe.tcpSocket.host
    string    Optional: Host name to connect to, defaults to the pod IP.
  spec.initContainers.[N].startupProbe.tcpSocket.port
    string    IntOrString is a type that can hold an int32 or a string.  When used in JSON or YAML marshalling and unmarshalling, it produces or consumes the inner type.  This allows you to have, for example, a JSON field that can accept a name or number.
  spec.initContainers.[N].startupProbe.timeoutSeconds
    integer    Number of seconds after which the probe times out. Defaults to 1 second. Minimum value is 1. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#container-probes
  spec.initContainers.[N].stdin
    boolean    Whether this container should allocate a buffer for stdin in the container runtime. If this is not set, reads from stdin in the container will always result in EOF. Default is false.
  spec.initContainers.[N].terminationMessagePath
    string    Optional: Path at which the file to which the container's termination message will be written is mounted into the container's filesystem. Message written is intended to be brief final status, such as an assertion failure message. Will be truncated by the node if greater than 4096 bytes. The total message length across all containers will be limited to 12kb. Defaults to /dev/termination-log. Cannot be updated.
  spec.initContainers.[N].terminationMessagePolicy
    string    Indicate how the termination message should be populated. File will use the contents of terminationMessagePath to populate the container status message on both success and failure. FallbackToLogsOnError will use the last chunk of container log output if the termination message file is empty and the container exited with an error. The log output is limited to 2048 bytes or 80 lines, whichever is smaller. Defaults to File. Cannot be updated.
    
    Possible enum values:
     - `"FallbackToLogsOnError"` will read the most recent contents of the container logs for the container status message when the container exits with an error and the terminationMessagePath has no contents.
     - `"File"` is the default behavior and will set the container status message to the contents of the container's terminationMessagePath when the container exits.
  spec.initContainers.[N].tty
    boolean    Whether this container should allocate a TTY for itself, also requires 'stdin' to be true. Default is false.
  spec.initContainers.[N].volumeMounts.[N].extendPathMode
    string    Extend the volume path by appending the pod metadata to the path according to specified  pattern. which provide a way of directory isolation and help prevent the writing conflict between different pods.
  spec.initContainers.[N].volumeMounts.[N].mountPath
    string    Path within the container at which the volume should be mounted.
  spec.initContainers.[N].volumeMounts.[N].name
    string    This must match the Name of a Volume.
  spec.initContainers.[N].volumeMounts.[N].readOnly
    boolean    Mounted read-only if true, read-write otherwise (false or unspecified). Defaults to false.
  spec.initContainers.[N].volumeMounts.[N].subPath
    string    Path within the volume from which the container's volume should be mounted. Defaults to "" (volume's root). Absolute paths cannot be used.
  spec.initContainers.[N].volumeMounts.[N].subPathExpr
    string    Expanded path within the volume from which the container's volume should be mounted. Behaves similarly to SubPath but environment variable references $(VAR_NAME) are expanded using the container's environment. Defaults to "" (volume's root). SubPathExpr and SubPath are mutually exclusive.
  spec.initContainers.[N].workingDir
    string    Container's working directory. If not specified, the container runtime's default will be used, which might be configured in the container image. Cannot be updated. Only absolute paths are supported
  spec.restartPolicy
    string    Restart policy for all containers within the pod. One of Always, OnFailure, Never. Default to Always. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle/#restart-policy
    
    Possible enum values:
     - `"Always"`
     - `"Never"`
     - `"OnFailure"`
  spec.setHostnameAsFQDN
    boolean    If true the pod's hostname will be configured as the pod's FQDN, rather than the leaf name (the default). In Linux containers, this means setting the FQDN in the hostname field of the kernel (the nodename field of struct utsname). In Windows containers, this means setting the registry value of hostname for the registry key HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters to FQDN. If a pod does not have FQDN, this has no effect. Default to false.
  spec.shareProcessNamespace
    boolean    Share a single process namespace between all of the containers in a pod. When this is set containers will be able to view and signal processes from other containers in the same pod, and the first process in each container will not be assigned PID 1. HostPID and ShareProcessNamespace cannot both be set. Optional: Default to false.
  spec.terminationGracePeriodSeconds
    integer    Optional duration in seconds the pod needs to terminate gracefully. May be decreased in delete request. Value must be non-negative integer. The value zero indicates stop immediately via the kill signal (no opportunity to shut down). If this value is nil, the default grace period will be used instead. The grace period is the duration in seconds after the processes running in the pod are sent a termination signal and the time when the processes are forcibly halted with a kill signal. Set this value longer than the expected cleanup time for your process. Defaults to 30 seconds.
  spec.volumes.[N].configMap.defaultMode
    integer    defaultMode is optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].configMap.items.[N].key
    string    key is the key to project.
  spec.volumes.[N].configMap.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].configMap.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.volumes.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.volumes.[N].configMap.optional
    boolean    optional specify whether the ConfigMap or its keys must be defined
  spec.volumes.[N].downwardAPI.defaultMode
    integer    Optional: mode bits to use on created files by default. Must be a Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.volumes.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.volumes.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].downwardAPI.items.[N].path
    string    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.volumes.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.volumes.[N].emptyDir.medium
    string    medium represents what type of storage medium should back this directory. The default is "" which means to use the node's default medium. Must be an empty string (default) or Memory. More info: https://kubernetes.io/docs/concepts/storage/volumes#emptydir
  spec.volumes.[N].emptyDir.sizeLimit
    string    sizeLimit is the total amount of local storage required for this EmptyDir volume. The size limit is also applicable for memory medium. The maximum usage on memory medium EmptyDir would be the minimum value between the SizeLimit specified here and the sum of memory limits of all containers in a pod. The default is nil which means that the limit is undefined. It takes effect only when medium is memory. More info: https://kubernetes.io/docs/concepts/storage/volumes/#emptydir
  spec.volumes.[N].name
    string    name of the volume. Must be a DNS_LABEL and unique within the pod. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.volumes.[N].persistentVolumeClaim.claimName
    string    claimName is the name of a PersistentVolumeClaim in the same namespace as the pod using this volume. More info: https://kubernetes.io/docs/concepts/storage/persistent-volumes#persistentvolumeclaims
  spec.volumes.[N].persistentVolumeClaim.readOnly
    boolean    readOnly Will force the ReadOnly setting in VolumeMounts. Default false.
  spec.volumes.[N].projected.defaultMode
    integer    defaultMode are the mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].projected.sources.[N].configMap.items.[N].key
    string    key is the key to project.
  spec.volumes.[N].projected.sources.[N].configMap.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].projected.sources.[N].configMap.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.volumes.[N].projected.sources.[N].configMap.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.volumes.[N].projected.sources.[N].configMap.optional
    boolean    optional specify whether the ConfigMap or its keys must be defined
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.apiVersion
    string    Version of the schema the FieldPath is written in terms of, defaults to "v1". Only "v1" is supported currently
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].fieldRef.fieldPath
    string    Path of the field to select in the specified API version. Only annotations, labels, uid, name and namespace are supported.
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].mode
    integer    Optional: mode bits used to set permissions on this file, must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].path
    string    Required: Path is the relative path name of the file to be created. Must not be absolute or contain the '..' path. Must be utf-8 encoded. The first item of the relative path must not start with '..'
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.containerName
    string    Container name: required for volumes, optional for env vars
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.divisor
    string    Specifies the output format of the exposed resources, defaults to "1". If divisor is set to zero or is not set, the configuration is displayed as zero, but actually still use the default "1". More info: https://kubernetes.io/docs/reference/kubernetes-api/common-definitions/quantity/#Quantity
  spec.volumes.[N].projected.sources.[N].downwardAPI.items.[N].resourceFieldRef.resource
    string    Required: resource to select, only resources limits and requests (limits.cpu, limits.memory, requests.cpu and requests.memory) are currently supported.
  spec.volumes.[N].projected.sources.[N].secret.items.[N].key
    string    key is the key to project.
  spec.volumes.[N].projected.sources.[N].secret.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].projected.sources.[N].secret.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.volumes.[N].projected.sources.[N].secret.name
    string    Name of the referent. More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/names/#names
  spec.volumes.[N].projected.sources.[N].secret.optional
    boolean    optional field specify whether the Secret or its key must be defined
  spec.volumes.[N].secret.defaultMode
    integer    defaultMode is Optional: mode bits used to set permissions on created files by default. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. Defaults to 0644. Directories within the path are not affected by this setting. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].secret.items.[N].key
    string    key is the key to project.
  spec.volumes.[N].secret.items.[N].mode
    integer    mode is Optional: mode bits used to set permissions on this file. Must be an octal value between 0000 and 0777 or a decimal value between 0 and 511. YAML accepts both octal and decimal values, JSON requires decimal values for mode bits. If not specified, the volume defaultMode will be used. This might be in conflict with other options that affect the file mode, like fsGroup, and the result can be other mode bits set.
  spec.volumes.[N].secret.items.[N].path
    string    path is the relative path of the file to map the key to. May not be an absolute path. May not contain the path element '..'. May not start with the string '..'.
  spec.volumes.[N].secret.optional
    boolean    optional field specify whether the Secret or its keys must be defined
  spec.volumes.[N].secret.secretName
    string    secretName is the name of the secret in the pod's namespace to use. More info: https://kubernetes.io/docs/concepts/storage/volumes#secret
  status.conditions.[N].lastProbeTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.conditions.[N].lastTransitionTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.conditions.[N].message
    string    Human-readable message indicating details about last transition.
  status.conditions.[N].reason
    string    Unique, one-word, CamelCase reason for the condition's last transition.
  status.conditions.[N].status
    string    Status is the status of the condition. Can be True, False, Unknown. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#pod-conditions
  status.conditions.[N].type
    string    Type is the type of the condition. More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#pod-conditions
  status.containerStatuses.[N].containerID
    string    Container's ID in the format '<type>://<container_id>'.
  status.containerStatuses.[N].image
    string    The image the container is running. More info: https://kubernetes.io/docs/concepts/containers/images.
  status.containerStatuses.[N].imageID
    string    ImageID of the container's image.
  status.containerStatuses.[N].lastState.running.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].lastState.terminated.containerID
    string    Container's ID in the format '<type>://<container_id>'
  status.containerStatuses.[N].lastState.terminated.exitCode
    integer    Exit status from the last termination of the container
  status.containerStatuses.[N].lastState.terminated.finishedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].lastState.terminated.message
    string    Message regarding the last termination of the container
  status.containerStatuses.[N].lastState.terminated.reason
    string    (brief) reason from the last termination of the container
  status.containerStatuses.[N].lastState.terminated.signal
    integer    Signal from the last termination of the container
  status.containerStatuses.[N].lastState.terminated.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].lastState.waiting.message
    string    Message regarding why the container is not yet running.
  status.containerStatuses.[N].lastState.waiting.reason
    string    (brief) reason the container is not yet running.
  status.containerStatuses.[N].name
    string    This must be a DNS_LABEL. Each container in a pod must have a unique name. Cannot be updated.
  status.containerStatuses.[N].ready
    boolean    Specifies whether the container has passed its readiness probe.
  status.containerStatuses.[N].restartCount
    integer    The number of times the container has been restarted.
  status.containerStatuses.[N].started
    boolean    Specifies whether the container has passed its startup probe. Initialized as false, becomes true after startupProbe is considered successful. Resets to false when the container is restarted, or if kubelet loses state temporarily. Is always true when no startupProbe is defined.
  status.containerStatuses.[N].state.running.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].state.terminated.containerID
    string    Container's ID in the format '<type>://<container_id>'
  status.containerStatuses.[N].state.terminated.exitCode
    integer    Exit status from the last termination of the container
  status.containerStatuses.[N].state.terminated.finishedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].state.terminated.message
    string    Message regarding the last termination of the container
  status.containerStatuses.[N].state.terminated.reason
    string    (brief) reason from the last termination of the container
  status.containerStatuses.[N].state.terminated.signal
    integer    Signal from the last termination of the container
  status.containerStatuses.[N].state.terminated.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.containerStatuses.[N].state.waiting.message
    string    Message regarding why the container is not yet running.
  status.containerStatuses.[N].state.waiting.reason
    string    (brief) reason the container is not yet running.
  status.initContainerStatuses.[N].containerID
    string    Container's ID in the format '<type>://<container_id>'.
  status.initContainerStatuses.[N].image
    string    The image the container is running. More info: https://kubernetes.io/docs/concepts/containers/images.
  status.initContainerStatuses.[N].imageID
    string    ImageID of the container's image.
  status.initContainerStatuses.[N].lastState.running.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].lastState.terminated.containerID
    string    Container's ID in the format '<type>://<container_id>'
  status.initContainerStatuses.[N].lastState.terminated.exitCode
    integer    Exit status from the last termination of the container
  status.initContainerStatuses.[N].lastState.terminated.finishedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].lastState.terminated.message
    string    Message regarding the last termination of the container
  status.initContainerStatuses.[N].lastState.terminated.reason
    string    (brief) reason from the last termination of the container
  status.initContainerStatuses.[N].lastState.terminated.signal
    integer    Signal from the last termination of the container
  status.initContainerStatuses.[N].lastState.terminated.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].lastState.waiting.message
    string    Message regarding why the container is not yet running.
  status.initContainerStatuses.[N].lastState.waiting.reason
    string    (brief) reason the container is not yet running.
  status.initContainerStatuses.[N].name
    string    This must be a DNS_LABEL. Each container in a pod must have a unique name. Cannot be updated.
  status.initContainerStatuses.[N].ready
    boolean    Specifies whether the container has passed its readiness probe.
  status.initContainerStatuses.[N].restartCount
    integer    The number of times the container has been restarted.
  status.initContainerStatuses.[N].started
    boolean    Specifies whether the container has passed its startup probe. Initialized as false, becomes true after startupProbe is considered successful. Resets to false when the container is restarted, or if kubelet loses state temporarily. Is always true when no startupProbe is defined.
  status.initContainerStatuses.[N].state.running.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].state.terminated.containerID
    string    Container's ID in the format '<type>://<container_id>'
  status.initContainerStatuses.[N].state.terminated.exitCode
    integer    Exit status from the last termination of the container
  status.initContainerStatuses.[N].state.terminated.finishedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].state.terminated.message
    string    Message regarding the last termination of the container
  status.initContainerStatuses.[N].state.terminated.reason
    string    (brief) reason from the last termination of the container
  status.initContainerStatuses.[N].state.terminated.signal
    integer    Signal from the last termination of the container
  status.initContainerStatuses.[N].state.terminated.startedAt
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
  status.initContainerStatuses.[N].state.waiting.message
    string    Message regarding why the container is not yet running.
  status.initContainerStatuses.[N].state.waiting.reason
    string    (brief) reason the container is not yet running.
  status.message
    string    A human readable message indicating details about why the pod is in this condition.
  status.phase
    string    The phase of a Pod is a simple, high-level summary of where the Pod is in its lifecycle. The conditions array, the reason and message fields, and the individual container status arrays contain more detail about the pod's status. There are five possible phase values:
    
    Pending: The pod has been accepted by the Kubernetes system, but one or more of the container images has not been created. This includes time before being scheduled as well as time spent downloading images over the network, which could take a while. Running: The pod has been bound to a node, and all of the containers have been created. At least one container is still running, or is in the process of starting or restarting. Succeeded: All containers in the pod have terminated in success, and will not be restarted. Failed: All containers in the pod have terminated, and at least one container has terminated in failure. The container either exited with non-zero status or was terminated by the system. Unknown: For some reason the state of the pod could not be obtained, typically due to an error in communicating with the host of the pod.
    
    More info: https://kubernetes.io/docs/concepts/workloads/pods/pod-lifecycle#pod-phase
    
    Possible enum values:
     - `"Failed"` means that all containers in the pod have terminated, and at least one container has terminated in a failure (exited with a non-zero exit code or was stopped by the system).
     - `"Pending"` means the pod has been accepted by the system, but one or more of the containers has not been started. This includes time before being bound to a node, as well as time spent pulling images onto the host.
     - `"Running"` means the pod has been bound to a node and all of the containers have been started. At least one container is still running or is in the process of being restarted.
     - `"Stopped"` means that the pod has been stopped
     - `"Succeeded"` means that all containers in the pod have voluntarily terminated with a container exit code of 0, and the system is not going to restart any of these containers.
     - `"Unknown"` means that for some reason the state of the pod could not be obtained, typically due to an error in communicating with the host of the pod. Deprecated: It isn't being set since 2015 (74da3b14b0c0f658b3bb8d2def5094686d0e9095)
  status.podIP
    string    IP address allocated to the pod. Routable at least within the cluster. Empty if not yet allocated.
  status.podIPs.[N].ip
    string    ip is an IP address (IPv4 or IPv6) assigned to the pod
  status.qosClass
    string    The Quality of Service (QOS) classification assigned to the pod based on resource requirements See PodQOSClass type for available QOS classes More info: https://git.k8s.io/community/contributors/design-proposals/node/resource-qos.md
    
    Possible enum values:
     - `"BestEffort"` is the BestEffort qos class.
     - `"Burstable"` is the Burstable qos class.
     - `"Guaranteed"` is the Guaranteed qos class.
  status.reason
    string    A brief CamelCase message indicating details about why the pod is in this state. e.g. 'Evicted'
  status.startTime
    string    Time is a wrapper around time.Time which supports correct marshaling to YAML and JSON.  Wrappers are provided for many of the factory methods that the time package offers.
```

## Output Examples

### Successful response example (HTTP 200)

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
    "activeDeadlineSeconds": 0,
    "affinity": {
      "nodeAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": {
          "nodeSelectorTerms": [
            {
              "matchExpressions": [
                {
                  "key": "string",
                  "operator": "DoesNotExist",
                  "values": [
                    "string"
                  ]
                }
              ]
            }
          ]
        }
      },
      "podAntiAffinity": {
        "preferredDuringSchedulingIgnoredDuringExecution": [
          {
            "podAffinityTerm": {
              "labelSelector": {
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
              },
              "namespaces": [
                "string"
              ],
              "topologyKey": "string"
            },
            "weight": 0
          }
        ],
        "requiredDuringSchedulingIgnoredDuringExecution": [
          {
            "labelSelector": {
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
            },
            "namespaces": [
              "string"
            ],
            "topologyKey": "string"
          }
        ]
      }
    },
    "containers": [
      {
        "args": [
          "string"
        ],
        "command": [
          "string"
        ],
        "env": [
          {
            "name": "string",
            "value": "string",
            "valueFrom": {
              "configMapKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              },
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              },
              "secretKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              }
            }
          }
        ],
        "envFrom": [
          {
            "configMapRef": {
              "name": "string",
              "optional": true
            },
            "prefix": "string",
            "secretRef": {
              "name": "string",
              "optional": true
            }
          }
        ],
        "image": "string",
        "lifecycle": {
          "postStart": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          },
          "preStop": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          }
        },
        "livenessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "name": "string",
        "ports": [
          {
            "containerPort": 0,
            "name": "string",
            "protocol": "SCTP"
          }
        ],
        "readinessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "resources": {
          "limits": {
            "{*}": "string"
          },
          "requests": {
            "{*}": "string"
          }
        },
        "restartPolicy": "string",
        "startupProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "stdin": true,
        "terminationMessagePath": "string",
        "terminationMessagePolicy": "FallbackToLogsOnError",
        "tty": true,
        "volumeMounts": [
          {
            "extendPathMode": "string",
            "mountPath": "string",
            "name": "string",
            "readOnly": true,
            "subPath": "string",
            "subPathExpr": "string"
          }
        ],
        "workingDir": "string"
      }
    ],
    "dnsConfig": {
      "nameservers": [
        "string"
      ],
      "options": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "searches": [
        "string"
      ]
    },
    "dnsPolicy": "Default",
    "extraEphemeralStorage": {
      "sizeInGiB": 0
    },
    "hostAliases": [
      {
        "hostnames": [
          "string"
        ],
        "ip": "string"
      }
    ],
    "hostname": "string",
    "imagePullSecrets": [
      {
        "name": "string"
      }
    ],
    "initContainers": [
      {
        "args": [
          "string"
        ],
        "command": [
          "string"
        ],
        "env": [
          {
            "name": "string",
            "value": "string",
            "valueFrom": {
              "configMapKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              },
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              },
              "secretKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              }
            }
          }
        ],
        "envFrom": [
          {
            "configMapRef": {
              "name": "string",
              "optional": true
            },
            "prefix": "string",
            "secretRef": {
              "name": "string",
              "optional": true
            }
          }
        ],
        "image": "string",
        "lifecycle": {
          "postStart": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          },
          "preStop": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          }
        },
        "livenessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "name": "string",
        "ports": [
          {
            "containerPort": 0,
            "name": "string",
            "protocol": "SCTP"
          }
        ],
        "readinessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "resources": {
          "limits": {
            "{*}": "string"
          },
          "requests": {
            "{*}": "string"
          }
        },
        "restartPolicy": "string",
        "startupProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "stdin": true,
        "terminationMessagePath": "string",
        "terminationMessagePolicy": "FallbackToLogsOnError",
        "tty": true,
        "volumeMounts": [
          {
            "extendPathMode": "string",
            "mountPath": "string",
            "name": "string",
            "readOnly": true,
            "subPath": "string",
            "subPathExpr": "string"
          }
        ],
        "workingDir": "string"
      }
    ],
    "restartPolicy": "Always",
    "setHostnameAsFQDN": true,
    "shareProcessNamespace": true,
    "terminationGracePeriodSeconds": 0,
    "volumes": [
      {
        "configMap": {
          "defaultMode": 0,
          "items": [
            {
              "key": "string",
              "mode": 0,
              "path": "string"
            }
          ],
          "name": "string",
          "optional": true
        },
        "downwardAPI": {
          "defaultMode": 0,
          "items": [
            {
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "mode": 0,
              "path": "string",
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              }
            }
          ]
        },
        "emptyDir": {
          "medium": "string",
          "sizeLimit": "string"
        },
        "name": "string",
        "persistentVolumeClaim": {
          "claimName": "string",
          "readOnly": true
        },
        "projected": {
          "defaultMode": 0,
          "sources": [
            {
              "configMap": {
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "name": "string",
                "optional": true
              },
              "downwardAPI": {
                "items": [
                  {
                    "fieldRef": {
                      "apiVersion": "string",
                      "fieldPath": "string"
                    },
                    "mode": 0,
                    "path": "string",
                    "resourceFieldRef": {
                      "containerName": "string",
                      "divisor": "string",
                      "resource": "string"
                    }
                  }
                ]
              },
              "secret": {
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "name": "string",
                "optional": true
              }
            }
          ]
        },
        "secret": {
          "defaultMode": 0,
          "items": [
            {
              "key": "string",
              "mode": 0,
              "path": "string"
            }
          ],
          "optional": true,
          "secretName": "string"
        }
      }
    ]
  },
  "status": {
    "conditions": [
      {
        "lastProbeTime": "string",
        "lastTransitionTime": "string",
        "message": "string",
        "reason": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "containerStatuses": [
      {
        "containerID": "string",
        "image": "string",
        "imageID": "string",
        "lastState": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        },
        "name": "string",
        "ready": true,
        "restartCount": 0,
        "started": true,
        "state": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        }
      }
    ],
    "initContainerStatuses": [
      {
        "containerID": "string",
        "image": "string",
        "imageID": "string",
        "lastState": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        },
        "name": "string",
        "ready": true,
        "restartCount": 0,
        "started": true,
        "state": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        }
      }
    ],
    "message": "string",
    "phase": "Failed",
    "podIP": "string",
    "podIPs": [
      {
        "ip": "string"
      }
    ],
    "qosClass": "BestEffort",
    "reason": "string",
    "startTime": "string"
  }
}
```
### Successful response example (HTTP 201)

```json
{
  "apiVersion": "cci/v2",
  "kind": "Pod",
  "metadata": {
    "annotations": {
      "openvessel.io/monitoring-aominfo": "08a2*************************c03:4257ecf3-7c47-43a3-86d2-d2b4d4aa3a20",
      "resource.cci.io/pod-size-specs": "2.00_4.0",
      "resource.cci.io/size": "2.00_4.0",
      "tenant.cci.io/tenant-id": "08a2*************************c03"
    },
    "creationTimestamp": "2024-10-09T16:11:23Z",
    "finalizers": [
      "billing.kubernetes.io/podbilling-finalizer"
    ],
    "labels": {
      "sys_enterprise_project_id": "0",
      "tenant.cci.io/tenant-id": "08a2*************************c03",
      "tenant.kubernetes.io/domain-id": "08a*************************ee60",
      "tenant.kubernetes.io/project-id": "08a2*************************c03"
    },
    "name": "test",
    "namespace": "test-api",
    "resourceVersion": "391095523",
    "uid": "ade5799e-9371-4c9f-ab77-0472e97211f8"
  },
  "spec": {
    "containers": [
      {
        "env": [
          {
            "name": "ENV1",
            "value": "false"
          },
          {
            "name": "ENV2",
            "value": "xxx"
          }
        ],
        "image": "nginx:latest",
        "name": "deploy-example",
        "resources": {
          "limits": {
            "cpu": "500m",
            "memory": "1Gi"
          },
          "requests": {
            "cpu": "500m",
            "memory": "1Gi"
          }
        },
        "terminationMessagePath": "/dev/termination-log",
        "terminationMessagePolicy": "File"
      }
    ],
    "dnsPolicy": "Default",
    "imagePullSecrets": [
      {
        "name": "imagepull-secret"
      }
    ],
    "restartPolicy": "Always",
    "terminationGracePeriodSeconds": 30
  },
  "status": {
    "phase": "Pending",
    "qosClass": "Guaranteed"
  }
}
```
### Successful response example (HTTP 202)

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
    "activeDeadlineSeconds": 0,
    "affinity": {
      "nodeAffinity": {
        "requiredDuringSchedulingIgnoredDuringExecution": {
          "nodeSelectorTerms": [
            {
              "matchExpressions": [
                {
                  "key": "string",
                  "operator": "DoesNotExist",
                  "values": [
                    "string"
                  ]
                }
              ]
            }
          ]
        }
      },
      "podAntiAffinity": {
        "preferredDuringSchedulingIgnoredDuringExecution": [
          {
            "podAffinityTerm": {
              "labelSelector": {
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
              },
              "namespaces": [
                "string"
              ],
              "topologyKey": "string"
            },
            "weight": 0
          }
        ],
        "requiredDuringSchedulingIgnoredDuringExecution": [
          {
            "labelSelector": {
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
            },
            "namespaces": [
              "string"
            ],
            "topologyKey": "string"
          }
        ]
      }
    },
    "containers": [
      {
        "args": [
          "string"
        ],
        "command": [
          "string"
        ],
        "env": [
          {
            "name": "string",
            "value": "string",
            "valueFrom": {
              "configMapKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              },
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              },
              "secretKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              }
            }
          }
        ],
        "envFrom": [
          {
            "configMapRef": {
              "name": "string",
              "optional": true
            },
            "prefix": "string",
            "secretRef": {
              "name": "string",
              "optional": true
            }
          }
        ],
        "image": "string",
        "lifecycle": {
          "postStart": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          },
          "preStop": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          }
        },
        "livenessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "name": "string",
        "ports": [
          {
            "containerPort": 0,
            "name": "string",
            "protocol": "SCTP"
          }
        ],
        "readinessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "resources": {
          "limits": {
            "{*}": "string"
          },
          "requests": {
            "{*}": "string"
          }
        },
        "restartPolicy": "string",
        "startupProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "stdin": true,
        "terminationMessagePath": "string",
        "terminationMessagePolicy": "FallbackToLogsOnError",
        "tty": true,
        "volumeMounts": [
          {
            "extendPathMode": "string",
            "mountPath": "string",
            "name": "string",
            "readOnly": true,
            "subPath": "string",
            "subPathExpr": "string"
          }
        ],
        "workingDir": "string"
      }
    ],
    "dnsConfig": {
      "nameservers": [
        "string"
      ],
      "options": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "searches": [
        "string"
      ]
    },
    "dnsPolicy": "Default",
    "extraEphemeralStorage": {
      "sizeInGiB": 0
    },
    "hostAliases": [
      {
        "hostnames": [
          "string"
        ],
        "ip": "string"
      }
    ],
    "hostname": "string",
    "imagePullSecrets": [
      {
        "name": "string"
      }
    ],
    "initContainers": [
      {
        "args": [
          "string"
        ],
        "command": [
          "string"
        ],
        "env": [
          {
            "name": "string",
            "value": "string",
            "valueFrom": {
              "configMapKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              },
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              },
              "secretKeyRef": {
                "key": "string",
                "name": "string",
                "optional": true
              }
            }
          }
        ],
        "envFrom": [
          {
            "configMapRef": {
              "name": "string",
              "optional": true
            },
            "prefix": "string",
            "secretRef": {
              "name": "string",
              "optional": true
            }
          }
        ],
        "image": "string",
        "lifecycle": {
          "postStart": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          },
          "preStop": {
            "exec": {
              "command": [
                "string"
              ]
            },
            "httpGet": {
              "host": "string",
              "httpHeaders": [
                {
                  "name": "string",
                  "value": "string"
                }
              ],
              "path": "string",
              "port": "string",
              "scheme": "HTTP"
            }
          }
        },
        "livenessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "name": "string",
        "ports": [
          {
            "containerPort": 0,
            "name": "string",
            "protocol": "SCTP"
          }
        ],
        "readinessProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "resources": {
          "limits": {
            "{*}": "string"
          },
          "requests": {
            "{*}": "string"
          }
        },
        "restartPolicy": "string",
        "startupProbe": {
          "exec": {
            "command": [
              "string"
            ]
          },
          "failureThreshold": 0,
          "httpGet": {
            "host": "string",
            "httpHeaders": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "path": "string",
            "port": "string",
            "scheme": "HTTP"
          },
          "initialDelaySeconds": 0,
          "periodSeconds": 0,
          "successThreshold": 0,
          "tcpSocket": {
            "host": "string",
            "port": "string"
          },
          "timeoutSeconds": 0
        },
        "stdin": true,
        "terminationMessagePath": "string",
        "terminationMessagePolicy": "FallbackToLogsOnError",
        "tty": true,
        "volumeMounts": [
          {
            "extendPathMode": "string",
            "mountPath": "string",
            "name": "string",
            "readOnly": true,
            "subPath": "string",
            "subPathExpr": "string"
          }
        ],
        "workingDir": "string"
      }
    ],
    "restartPolicy": "Always",
    "setHostnameAsFQDN": true,
    "shareProcessNamespace": true,
    "terminationGracePeriodSeconds": 0,
    "volumes": [
      {
        "configMap": {
          "defaultMode": 0,
          "items": [
            {
              "key": "string",
              "mode": 0,
              "path": "string"
            }
          ],
          "name": "string",
          "optional": true
        },
        "downwardAPI": {
          "defaultMode": 0,
          "items": [
            {
              "fieldRef": {
                "apiVersion": "string",
                "fieldPath": "string"
              },
              "mode": 0,
              "path": "string",
              "resourceFieldRef": {
                "containerName": "string",
                "divisor": "string",
                "resource": "string"
              }
            }
          ]
        },
        "emptyDir": {
          "medium": "string",
          "sizeLimit": "string"
        },
        "name": "string",
        "persistentVolumeClaim": {
          "claimName": "string",
          "readOnly": true
        },
        "projected": {
          "defaultMode": 0,
          "sources": [
            {
              "configMap": {
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "name": "string",
                "optional": true
              },
              "downwardAPI": {
                "items": [
                  {
                    "fieldRef": {
                      "apiVersion": "string",
                      "fieldPath": "string"
                    },
                    "mode": 0,
                    "path": "string",
                    "resourceFieldRef": {
                      "containerName": "string",
                      "divisor": "string",
                      "resource": "string"
                    }
                  }
                ]
              },
              "secret": {
                "items": [
                  {
                    "key": "string",
                    "mode": 0,
                    "path": "string"
                  }
                ],
                "name": "string",
                "optional": true
              }
            }
          ]
        },
        "secret": {
          "defaultMode": 0,
          "items": [
            {
              "key": "string",
              "mode": 0,
              "path": "string"
            }
          ],
          "optional": true,
          "secretName": "string"
        }
      }
    ]
  },
  "status": {
    "conditions": [
      {
        "lastProbeTime": "string",
        "lastTransitionTime": "string",
        "message": "string",
        "reason": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "containerStatuses": [
      {
        "containerID": "string",
        "image": "string",
        "imageID": "string",
        "lastState": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        },
        "name": "string",
        "ready": true,
        "restartCount": 0,
        "started": true,
        "state": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        }
      }
    ],
    "initContainerStatuses": [
      {
        "containerID": "string",
        "image": "string",
        "imageID": "string",
        "lastState": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        },
        "name": "string",
        "ready": true,
        "restartCount": 0,
        "started": true,
        "state": {
          "running": {
            "startedAt": "string"
          },
          "terminated": {
            "containerID": "string",
            "exitCode": 0,
            "finishedAt": "string",
            "message": "string",
            "reason": "string",
            "signal": 0,
            "startedAt": "string"
          },
          "waiting": {
            "message": "string",
            "reason": "string"
          }
        }
      }
    ],
    "message": "string",
    "phase": "Failed",
    "podIP": "string",
    "podIPs": [
      {
        "ip": "string"
      }
    ],
    "qosClass": "BestEffort",
    "reason": "string",
    "startTime": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
