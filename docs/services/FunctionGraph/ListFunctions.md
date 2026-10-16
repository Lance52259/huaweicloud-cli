# ListFunctions

获取函数列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --func_name
    optional    string    query    函数名称。支持模糊查询
  --marker
    optional    string    query    上一次查询到的最后的记录位置。
  --maxitems
    optional    string    query    每次查询获取的最大函数记录数量
    最大值：400
    如果不提供该值或者提供的值大于400或等于0，则使用默认值：400
    如果该值小于0，则返回参数错误。
  --package_name
    optional    string    query    自定义分组名称。
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListFunctions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListFunctions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "func_name": "value",
    "marker": "value",
    "maxitems": "value",
    "package_name": "value"
  }
}
```

```bash
hcloud FunctionGraph ListFunctions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  functions.[N].resource_id
    string    资源id。
  functions.[N].func_urn
    string    函数的URN（Uniform Resource Name），唯一标识函数。
  functions.[N].func_name
    string    函数名称。
  functions.[N].domain_id
    string    域名id。
  functions.[N].namespace
    string    租户的project id。
  functions.[N].project_name
    string    租户的project name。
  functions.[N].package
    string    函数所属的分组Package，用于用户针对函数的自定义分组。
  functions.[N].runtime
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
  functions.[N].timeout
    integer    函数执行超时时间，超时函数将被强行停止，范围3～259200秒。
  functions.[N].handler
    string    函数执行入口
    规则：xx.xx，必须包含“. ”
    举例：对于node.js函数：myfunction.handler，则表示函数的文件名为myfunction.js，执行的入口函数名为handler。
  functions.[N].memory_size
    integer    函数消耗的内存。
    单位M。
    取值范围为：128、256、512、768、1024、1280、1536、1792、2048、2560、3072、3584、4096。
    最小值为128，最大值为4096。
  functions.[N].gpu_memory
    integer    函数消耗的显存，只支持自定义运行时与自定义镜像函数配置GPU。
    单位MB。
    取值范围为：1024、2048、3072、4096、5120、6144、7168、8192、9216、10240、11264、12288、13312、14336、15360、16384。
    最小值为1024，最大值为16384。
  functions.[N].cpu
    integer    函数占用的cpu资源。
    单位为millicore（1 core=1000 millicores）。
    取值与MemorySize成比例，默认是128M内存占0.1个核（100 millicores）。
  functions.[N].code_type
    string    函数代码类型，取值有5种。
    inline: UI在线编辑代码。
    zip: 函数代码为zip包。
    obs: 函数代码来源于obs存储。
    jar: 函数代码为jar包，主要针对Java函数。
    Custom-Image-Swr: 函数代码来源与SWR自定义镜像。
  functions.[N].code_url
    string    当CodeType为obs时，该值为函数代码包在OBS上的地址，CodeType为其他值时，该字段为空。
  functions.[N].code_filename
    string    函数的文件名，当CodeType为jar/zip时必须提供该字段，inline和obs不需要提供。
  functions.[N].code_size
    integer    函数大小，单位：字节。
  functions.[N].user_data
    string    用户自定义的name/value信息。 在函数中使用的参数。 举例：如函数要访问某个主机，可以设置自定义参数：Host={host_ip}，最多定义20个，总长度不超过4KB。
  functions.[N].encrypted_user_data
    string    用户自定义的name/value信息，用于需要加密的配置。
  functions.[N].digest
    string    函数代码SHA512 hash值，用于判断函数是否变化。
  functions.[N].version
    string    函数版本号。
  functions.[N].image_name
    string    函数版本的内部标识。
  functions.[N].xrole
    string    函数使用的权限委托名称，需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。
  functions.[N].app_xrole
    string    函数app使用的权限委托名称，需要IAM支持，并在IAM界面创建委托，当函数需要访问其他服务时，必须提供该字段。
  functions.[N].description
    string    函数描述。
  functions.[N].last_modified
    string    函数最后一次更新时间。
  functions.[N].func_vpc_id
    string    用户的vpcid。
  functions.[N].strategy_config.concurrency
    integer    单函数最大实例数，v1取值0和-1，v2取值-1到1000
    -1代表该函数实例数无限制
    0代表该函数被禁用
  functions.[N].strategy_config.concurrent_num
    integer    单实例并发数，v2版本才支持，取值1到1000
  functions.[N].extend_config
    string    函数扩展配置。
  functions.[N].initializer_handler
    string    函数初始化入口，规则：xx.xx，必须包含“. ”。当配置初始化函数时，此参数必填。
    举例：对于node.js函数：myfunction.initializer，则表示函数的文件名为myfunction.js，初始化的入口函数名为initializer。
  functions.[N].initializer_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～300秒。当配置初始化函数时，此参数必填。
  functions.[N].pre_stop_handler
    string    函数预停止函数的入口，规则：xx.xx，必须包含“. ”。
    举例：对于node.js函数：myfunction.pre_stop_handler，则表示函数的文件名为myfunction.js，初始化的入口函数名为pre_stop_handler。
  functions.[N].pre_stop_timeout
    integer    初始化超时时间，超时函数将被强行停止，范围1～90秒。
  functions.[N].enterprise_project_id
    string    企业项目ID，在企业用户创建函数时必填。
  functions.[N].long_time
    boolean    是否允许进行长时间超时设置。
  functions.[N].log_group_id
    string    自定义日志查询组id
  functions.[N].log_stream_id
    string    自定义日志查询流id
  functions.[N].type
    string    v2表示为正式版本,v1为废弃版本。
  functions.[N].fail_count
    integer    函数最近1天内执行失败的次数。
  functions.[N].is_bridge_function
    boolean    是否为bridge函数
  functions.[N].bind_bridge_funcUrns.[N]
    array<string>    绑定bridge函数的urn列表
  next_marker
    integer    函数下次记录读取位置。
  count
    integer    满足查询条件的函数总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "functions": [
    {
      "code_filename": "index.js",
      "code_size": 272,
      "code_type": "inline",
      "cpu": 300,
      "digest": "decbce6939297b0b5ec6d1a23bf9c725870f5e69fc338a89a6a4029264688dc26338f56d08b6535de47f15ad538e22ca66613b9a46f807d50b687bb53fded1c6",
      "domain_id": "cff01_hk",
      "func_code": {},
      "func_name": "test",
      "func_urn": "urn:fss:xxxxxxxxx:7aad83af3e8d42e99ac194e8419e2c9b:function:default:test",
      "handler": "test.handler",
      "image_name": "latest-191025153727@zehht",
      "initializer_handler": "index.initializer",
      "initializer_timeout": 3,
      "last_modified": "2019-10-25T15:37:27+08:00",
      "last_modified_utc": 1571989047,
      "memory_size": 128,
      "namespace": "7aad83af3e8d42e99ac194e8419e2c9b",
      "package": "default",
      "pre_stop_handler": "index.pre_stop_handler",
      "pre_stop_timeout": 3,
      "project_name": "xxxxxxxx",
      "resource_id": "0d075978-5a54-4ee1-8e24-ff5bd070xxxx:test",
      "runtime": "Node.js6.10",
      "strategy_config": {
        "concurrency": 0
      },
      "timeout": 3,
      "version": "latest",
      "xrole": "cff"
    }
  ],
  "next_marker": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
