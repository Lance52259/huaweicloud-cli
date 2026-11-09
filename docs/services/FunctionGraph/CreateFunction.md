# CreateFunction

创建指定的函数。

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/fgs/functions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --func_name
    required    string    body    函数名称。
  --handler
    required    string    body    函数执行入口
    规则：xx.xx，必须包含“. ”；自定义镜像函数handler为“-”
    举例：对于node.js函数：myfunction.handler，则表示函数的文件名为myfunction.js，执行的入口函数名为handler。
  --memory_size
    required    integer    body    函数消耗的内存。
    单位M。
    取值范围为：128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096。
    最小值为128，最大值为4096。
  --package
    required    string    body    函数所属的分组Package，用于用户针对函数的自定义分组。
  --runtime
    required    string    body    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  --timeout
    required    integer    body    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  --app_xrole
    optional    string    body    函数执行委托。可为函数执行单独配置执行委托，这将减小不必要的性能损耗；不单独配置执行委托时，函数执行和函数配置将使用同一委托。
  --code_encrypt_kms_key_id
    optional    string    body    用于用户代码加密的kms主秘钥ID。
  --code_filename
    optional    string    body    函数的文件名，当CodeType为jar/zip时必须提供该字段，CodeType为其他值时不需要提供。
  --code_type
    optional    string    body    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
    创建自定义镜像函数此参数非必填，其他类型函数此参数必填。
  --code_url
    optional    string    body    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  --custom_image.args
    optional    string    body    启动容器镜像的命令行参数
  --custom_image.command
    optional    string    body    启动容器镜像的命令
  --custom_image.enabled
    optional    boolean    body    是否启用
  --custom_image.gid
    optional    string    body    镜像容器的用户组id
  --custom_image.image
    optional    string    body    镜像地址
  --custom_image.is_public
    optional    boolean    body    是否是公共镜像
  --custom_image.uid
    optional    string    body    镜像容器的用户id
  --custom_image.working_dir
    optional    string    body    镜像容器工作目录
  --depend_version_list.[N]
    optional    array<string>    body    依赖版本id列表
  --description
    optional    string    body    函数描述。
  --domain_names
    optional    string    body    vpc中配置的内网域名。在函数配置调用DNS服务的接口解析内网域名时，则函数必须具备读取DNS资源权限的委托。
  --enable_dynamic_memory
    optional    boolean    body    是否启动动态内存配置
  --enable_lts_log
    optional    boolean    body    是否开启日志，缺省值为false。创建函数时，若此开关为true，且未传入log_config，则由FunctionGraph自动创建日志组日志流。
  --encrypted_user_data
    optional    string    body    用户自定义的name/value信息，用于需要加密的配置。举例：如配置加密密码，可以设置自定义参数：password={1234}，最多定义20个，总长度不超过4KB。
  --enterprise_project_id
    optional    string    body    企业项目ID，在企业用户创建函数时必填。
  --func_code.file
    optional    string    body    函数代码，如果不为空必须进行base64编码，为空时使用默认的代码。
  --func_code.link
    optional    string    body    函数代码链接。
  --func_vpc.cidr
    optional    string    body    子网掩码。
  --func_vpc.domain_id
    optional    string    body    域名id。
  --func_vpc.gateway
    optional    string    body    网关。
  --func_vpc.is_safety
    optional    boolean    body    是否开启安全访问。开启时，需要您自行配置VPCEP网络但可以提供更安全的VPC连接访问并打通内网域名。注意：开启后无法关闭。
  --func_vpc.namespace
    optional    string    body    租户的project id。
  --func_vpc.security_groups.[N]
    optional    array<string>    body    安全组
  --func_vpc.subnet_id
    optional    string    body    子网编号。
  --func_vpc.subnet_name
    optional    string    body    子网名称。
  --func_vpc.vpc_id
    optional    string    body    虚拟私有云唯一标识。
  --func_vpc.vpc_name
    optional    string    body    虚拟私有云名称。
  --gpu_memory
    optional    integer    body    函数消耗的显存，只支持自定义运行时与自定义镜像函数配置GPU。
    单位MB。
    取值范围为：1024、2048、3072、4096、5120、6144、7168、8192、9216、10240、11264、12288、13312、14336、15360、16384。
    最小值为1024，最大值为16384。
  --gpu_type
    optional    string    body    显卡类型。
  --initializer_handler
    optional    string    body    函数初始化入口，规则：xx.xx，必须包含“. ”。当配置初始化函数时，此参数必填。
    举例：对于node.js函数：myfunction.initializer，则表示函数的文件名为myfunction.js，初始化的入口函数名为initializer。
  --initializer_timeout
    optional    integer    body    初始化超时时间，超时函数将被强行停止，范围1～300秒。当配置初始化函数时，此参数必填。
  --is_stateful_function
    optional    boolean    body    是否支持有状态，如果需要支持，需要固定传参为true，v2版本支持
  --log_config.group_id
    optional    string    body    函数绑定日志组ID。
  --log_config.group_name
    optional    string    body    函数绑定日志组名。
  --log_config.stream_id
    optional    string    body    函数绑定日志流ID。
  --log_config.stream_name
    optional    string    body    函数绑定日志流名。
  --lts_custom_tag.{*}
    optional    string    body    自定义日志标签。函数执行时，可以按照自定义标签配置上报标签到云日志服务(LTS)，用户可以通过标签对日志进行过滤筛选。
  --mount_config.func_mounts.[N].local_mount_path
    optional    string    body    函数访问路径，func_mounts非空时必选。
  --mount_config.func_mounts.[N].mount_resource
    optional    string    body    挂载资源ID（对应云服务ID），func_mounts非空时必选。
  --mount_config.func_mounts.[N].mount_share_path
    optional    string    body    远端挂载路径（例如192.168.0.12:/data），如果mount_type为ecs，必选。
  --mount_config.func_mounts.[N].mount_type
    optional    string    body    挂载类型(sfs/sfsTurbo/ecs)，func_mounts非空时必选。
  --mount_config.mount_user.user_group_id
    optional    integer    body    用户组ID(-1~65534的非0整数)
  --mount_config.mount_user.user_id
    optional    integer    body    用户ID(-1~65534的非0整数)
  --network_controller.disable_public_network
    optional    boolean    body    禁止公网访问开关。
  --network_controller.trigger_access_vpcs.[N].vpc_id
    optional    string    body    vpc ID。
  --network_controller.trigger_access_vpcs.[N].vpc_name
    optional    string    body    vpc名称。
  --pre_stop_handler
    optional    string    body    函数预停止函数的入口，规则：xx.xx，必须包含“. ”。
    举例：对于node.js函数：myfunction.pre_stop_handler，则表示函数的文件名为myfunction.js，初始化的入口函数名为pre_stop_handler。
  --pre_stop_timeout
    optional    integer    body    初始化超时时间，超时函数将被强行停止，范围1～90秒。
  --tags
    optional    string    body    函数标签。
  --type
    optional    string    body    函数版本；部分局点只支持v1函数，缺省值则为v1
  --user_data
    optional    string    body    用户自定义的name/value信息。 在函数中使用的参数。 举例：如函数要访问某个主机，可以设置自定义参数：Host={host_ip}，最多定义20个，总长度不超过4KB。
  --user_data_encrypt_kms_key_id
    optional    string    body    用于环境变量加密的kms主秘钥ID。
  --xrole
    optional    string    body    函数配置委托。需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。配置后用户可以通过函数执行入口方法中的context参数获取具有委托中权限的token、ak、sk，用于访问其他云服务。如果用户函数不访问任何云服务，则不用提供委托名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud FunctionGraph CreateFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph CreateFunction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app_xrole": "string",
    "code_encrypt_kms_key_id": "string",
    "code_filename": "string",
    "code_type": "inline",
    "code_url": "string",
    "custom_image": {
      "args": "string",
      "command": "string",
      "enabled": true,
      "gid": "string",
      "image": "string",
      "is_public": true,
      "uid": "string",
      "working_dir": "string"
    },
    "depend_version_list": [
      {}
    ],
    "description": "string",
    "domain_names": "string",
    "enable_dynamic_memory": true,
    "enable_lts_log": true,
    "encrypted_user_data": "string",
    "enterprise_project_id": "string",
    "func_code": {
      "file": "string",
      "link": "string"
    },
    "func_name": "string",
    "func_vpc": {
      "cidr": "string",
      "domain_id": "string",
      "gateway": "string",
      "is_safety": true,
      "namespace": "string",
      "security_groups": [
        {}
      ],
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    },
    "gpu_memory": 0,
    "gpu_type": "nvidia-a30",
    "handler": "string",
    "initializer_handler": "string",
    "initializer_timeout": 0,
    "is_stateful_function": true,
    "log_config": {
      "group_id": "string",
      "group_name": "string",
      "stream_id": "string",
      "stream_name": "string"
    },
    "lts_custom_tag": {
      "{*}": "value"
    },
    "memory_size": 0,
    "mount_config": {
      "func_mounts": [
        {
          "local_mount_path": "string",
          "mount_resource": "string",
          "mount_share_path": "string",
          "mount_type": "string"
        }
      ],
      "mount_user": {
        "user_group_id": 0,
        "user_id": 0
      }
    },
    "network_controller": {
      "disable_public_network": true,
      "trigger_access_vpcs": [
        {
          "vpc_id": "string",
          "vpc_name": "string"
        }
      ]
    },
    "package": "string",
    "pre_stop_handler": "string",
    "pre_stop_timeout": 0,
    "runtime": "Java8",
    "tags": "string",
    "timeout": 0,
    "type": "v1",
    "user_data": "{\"host\":\"192.168.0.1\"}",
    "user_data_encrypt_kms_key_id": "string",
    "xrole": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud FunctionGraph CreateFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  func_id
    string    函数id，唯一标识函数。
  func_urn
    string    函数的URN（Uniform Resource Name），唯一标识函数。
  func_name
    string    函数名称。
  domain_id
    string    域名id。
  namespace
    string    租户的project id。
  project_name
    string    租户的project name。
  package
    string    函数所属的分组Package，用于用户针对函数的自定义分组。
  runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  timeout
    integer    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  handler
    string    函数执行入口
    规则：xx.xx，必须包含“. ”
    举例：对于node.js函数：myfunction.handler，则表示函数的文件名为myfunction.js，执行的入口函数名为handler。
  memory_size
    integer    函数消耗的内存。
    单位M。
    取值范围为：128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096。
    最小值为128，最大值为4096。
  gpu_memory
    integer    函数消耗的显存，只支持自定义运行时与自定义镜像函数配置GPU。
    单位MB。
    取值范围为：1024、2048、3072、4096、5120、6144、7168、8192、9216、10240、11264、12288、13312、14336、15360、16384。
    最小值为1024，最大值为16384。
  cpu
    integer    函数占用的cpu资源。
    单位为millicore（1 core=1000 millicores）。
    取值与MemorySize成比例，默认是128M内存占0.1个核（100 millicores）。
  code_type
    string    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
  code_url
    string    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  code_filename
    string    函数的文件名，当CodeType为jar/zip时必须提供该字段，inline和obs不需要提供。
  code_size
    integer    函数大小，单位：字节。
  domain_names
    string    函数配置的需要支持域名解析的内网域名。
  user_data
    string    用户自定义的name/value信息。 在函数中使用的参数。 举例：如函数要访问某个主机，可以设置自定义参数：Host={host_ip}，最多定义20个，总长度不超过4KB。
  encrypted_user_data
    string    用户自定义的name/value信息，用于需要加密的配置。
  digest
    string    函数代码SHA512 hash值，用于判断函数是否变化。
  version
    string    函数版本号。
  image_name
    string    函数版本的内部标识。
  xrole
    string    函数使用的权限委托名称，需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。
  app_xrole
    string    函数app使用的权限委托名称，需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。
  description
    string    函数描述。
  last_modified
    string    函数最后一次更新时间。
  func_vpc.domain_id
    string    域名id。
  func_vpc.namespace
    string    租户的project id。
  func_vpc.vpc_name
    string    虚拟私有云名称。
  func_vpc.vpc_id
    string    虚拟私有云唯一标识。
  func_vpc.subnet_name
    string    子网名称。
  func_vpc.subnet_id
    string    子网编号。
  func_vpc.cidr
    string    子网掩码。
  func_vpc.gateway
    string    网关。
  func_vpc.security_groups.[N]
    array<string>    安全组
  func_vpc.is_safety
    boolean    是否开启安全访问。开启时，需要您自行配置VPCEP网络但可以提供更安全的VPC连接访问并打通内网域名。注意：开启后无法关闭。
  mount_config.mount_user.user_id
    integer    用户ID(-1~65534的非0整数)
  mount_config.mount_user.user_group_id
    integer    用户组ID(-1~65534的非0整数)
  mount_config.func_mounts.[N].mount_type
    string    挂载类型(sfs/sfsTurbo/ecs)，func_mounts非空时必选。
  mount_config.func_mounts.[N].mount_resource
    string    挂载资源ID（对应云服务ID），func_mounts非空时必选。
  mount_config.func_mounts.[N].mount_share_path
    string    远端挂载路径（例如192.168.0.12:/data），如果mount_type为ecs，必选。
  mount_config.func_mounts.[N].local_mount_path
    string    函数访问路径，func_mounts非空时必选。
  reserved_instance_count
    integer    函数预留实例数量。
  depend_list.[N]
    array<string>    依赖id列表
  depend_version_list.[N]
    array<string>    依赖版本id列表
  strategy_config.concurrency
    integer    单函数最大实例数，v1取值0和-1，v2取值-1到1000
    -1代表该函数实例数无限制
    0代表该函数被禁用
  strategy_config.concurrent_num
    integer    单实例并发数，v2版本才支持，取值1到1000
  extend_config
    string    函数扩展配置。
  dependencies.[N].id
    string    依赖包版本ID。
  dependencies.[N].owner
    string    依赖包属主的domainId。
  dependencies.[N].link
    string    依赖包在OBS上的链接。
  dependencies.[N].runtime
    string    FunctionGraph函数的执行环境
    Java8: Java语言8版本。
    Java11: Java语言11版本。
    Java17: Java语言17版本（当前仅支持华北-乌兰察布二零二）
    Python2.7: Python语言2.7版本。
    Python3.6: Pyton语言3.6版本。
    Python3.9: Python语言3.9版本。
    Python3.10: Python语言3.10版本。
    Go1.8: Go语言1.8版本。
    Go1.x: Go语言1.x版本。
    Node.js6.10: Nodejs语言6.10版本。
    Node.js8.10: Nodejs语言8.10版本。
    Node.js10.16: Nodejs语言10.16版本。
    Node.js12.13: Nodejs语言12.13版本。
    Node.js14.18: Nodejs语言14.18版本。
    Node.js16.17: Nodejs语言16.17版本。
    Node.js18.15: Nodejs语言18.15版本。
    C#(.NET Core 2.0): C#语言2.0版本。
    C#(.NET Core 2.1): C#语言2.1版本。
    C#(.NET Core 3.1): C#语言3.1版本。
    C#(.NET Core 6.0): C#语言6.0版本（当前仅支持华北-乌兰察布二零二）。
    Custom: 自定义运行时。
    PHP7.3: Php语言7.3版本。
    PHP8.3: Php语言8.3版本。
    Cangjie1.0：仓颉语言1.0版本。
    http: HTTP函数。
    Custom Image: 自定义镜像函数。
  dependencies.[N].etag
    string    依赖包的md5值
  dependencies.[N].size
    integer    依赖包大小。
  dependencies.[N].name
    string    依赖包名称。
  dependencies.[N].description
    string    依赖包描述。
  dependencies.[N].file_name
    string    依赖包文件名，如果创建方式为zip时。
  dependencies.[N].version
    integer    依赖包版本编号。
  dependencies.[N].dep_id
    string    依赖包ID
  dependencies.[N].last_modified
    integer    依赖包最后一次更新时间。
  initializer_handler
    string    函数初始化入口，规则：xx.xx，必须包含“. ”。当配置初始化函数时，此参数必填。
    举例：对于node.js函数：myfunction.initializer，则表示函数的文件名为myfunction.js，初始化的入口函数名为initializer。
  initializer_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～300秒。当配置初始化函数时，此参数必填。
  pre_stop_handler
    string    函数预停止函数的入口，规则：xx.xx，必须包含“. ”。
    举例：对于node.js函数：myfunction.pre_stop_handler，则表示函数的文件名为myfunction.js，初始化的入口函数名为pre_stop_handler。
  pre_stop_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～90秒。
  enterprise_project_id
    string    企业项目ID，在企业用户创建函数时必填。
  long_time
    boolean    是否允许进行长时间超时设置。
  log_group_id
    string    自定义日志查询组id
  log_stream_id
    string    自定义日志查询流id
  type
    string    v2表示为正式版本,v1为废弃版本。
  enable_cloud_debug
    string    适配CloudDebug场景，是否开启云调试（已废弃）
  enable_dynamic_memory
    boolean    是否启动动态内存配置
  is_stateful_function
    boolean    是否支持有状态，如果需要支持，需要固定传参为true，v2版本支持
  custom_image.enabled
    boolean    是否启用
  custom_image.image
    string    镜像地址
  custom_image.command
    string    启动容器镜像的命令
  custom_image.args
    string    启动容器镜像的命令行参数
  custom_image.working_dir
    string    镜像容器工作目录
  custom_image.uid
    string    镜像容器的用户id
  custom_image.gid
    string    镜像容器的用户组id
  custom_image.is_public
    boolean    是否是公共镜像
  is_bridge_function
    boolean    是否为bridge函数
  apig_route_enable
    boolean    是否配置下沉apig路由规则。
  heartbeat_handler
    string    心跳函数函数的入口，规则：xx.xx，必须包含“. ”，只支持JAVA运行时配置。
    心跳函数入口需要与函数执行入口在同一文件下。在开启心跳函数配置时，此参数必填。
  enable_class_isolation
    boolean    类隔离开关，只支持JAVA运行时配置。开启类隔离后可以支持Kafka转储并提升类加载效率，但也可能会导致某些兼容性问题，请谨慎开启。
  gpu_type
    string    显卡类型。
  allow_ephemeral_storage
    boolean    是否支持配置临时存储。
  ephemeral_storage
    integer    临时存储大小。默认情况下会为函数的/tmp目录分配512MB的空间。您可以通过临时存储设置将函数的/tmp目录大小调整为10G。
  network_controller.disable_public_network
    boolean    禁止公网访问开关。
  network_controller.trigger_access_vpcs.[N].vpc_name
    string    vpc名称。
  network_controller.trigger_access_vpcs.[N].vpc_id
    string    vpc ID。
  resource_id
    string    资源id。
  is_return_stream
    boolean    是否返回流式数据（已废弃）
  enable_auth_in_header
    boolean    是否允许在请求头中添加鉴权信息，只支持自定义镜像函数（创建函数时不支持修改）
  enable_lts_log
    boolean    是否开启日志。
  lts_custom_tag.{*}
    string    自定义日志标签。函数执行时，可以按照自定义标签配置上报标签到云日志服务(LTS)，用户可以通过标签对日志进行过滤筛选。
  user_data_encrypt_kms_key_id
    string    用于环境变量加密的kms主秘钥ID。
  code_encrypt_kms_key_id
    string    用于用户代码加密的kms主秘钥ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code_filename": "index.py",
  "code_size": 100,
  "code_type": "inline",
  "cpu": 300,
  "digest": "1c8610d1870731a818a037f1d2adf3223e8ac351aeb293fb1f8eabd2e9820069a61ed8b5d38182e760adc33a307d0e957afc357f415cd8c9c3ff6f0426fd85cd",
  "domain_id": "14ee2e3501124efcbca7998baa24xxxx",
  "encrypted_user_data": "{\"password\":\"\"}",
  "func_code": {},
  "func_name": "TestCreateFunctionInPythonSdk",
  "func_urn": "urn:fss:xxxxxxxxx:c3b2459a6d5e4b548e6777e57852692d:function:default:TestCreateFunctionInPythonSdk:latest",
  "handler": "index.handler",
  "image_name": "latest-191025153727@zehht",
  "last_modified": "2019-10-25T15:37:27+08:00",
  "last_modified_utc": 1571989047,
  "memory_size": 128,
  "mount_config": {
    "func_mounts": [
      {
        "local_mount_path": "/mnt",
        "mount_resource": "268xxx-d3xx-4cxx-98xx-d1dbxxx",
        "mount_type": "sfsTurbo"
      }
    ],
    "mount_user": {
      "user_group_id": -1,
      "user_id": -1
    }
  },
  "namespace": "46b6f338fc3445b8846c71dfb1fbxxxx",
  "package": "default",
  "project_name": "xxxxxxxxxx",
  "runtime": "Python3.6",
  "strategy_config": {
    "concurrency": 0
  },
  "timeout": 3,
  "version": "latest"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "FSS.0401",
  "error_msg": "not permit"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "FSS.0401",
  "error_msg": "not permit"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "FSS.0401",
  "error_msg": "not permit"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
