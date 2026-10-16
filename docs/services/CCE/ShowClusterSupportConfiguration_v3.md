# ShowClusterSupportConfiguration

该API用于根据集群版本类型等查询集群支持的详细配置项，用于集群创建时指定。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/clusters/configuration/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --clusterID
    optional    string    query    **参数解释**：
    该参数用于获取指定集群支持的配置项
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --clusterType
    optional    string    query    **参数解释**：
    该参数用于过滤集群架构
    **约束限制**：
    不涉及
    **取值范围**：
    - ARM64: 仅获取鲲鹏集群支持的配置项
    
    **默认取值**：
    不涉及
  --clusterVersion
    optional    string    query    **参数解释**：
    该参数用于获取指定集群版本支持的配置项
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --networkMode
    optional    string    query    **参数解释**：
    该参数用于过滤掉集群网络模型相关配置项
    **约束限制**：
    不涉及
    **取值范围**：
    - eni: 过滤掉云原生网络2.0模型相关配置
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CCE ShowClusterSupportConfiguration/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCE ShowClusterSupportConfiguration/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "clusterID": "value",
    "clusterType": "value",
    "clusterVersion": "value",
    "networkMode": "value"
  }
}
```

```bash
hcloud CCE ShowClusterSupportConfiguration/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.[N].name
    string    **参数解释**：
    参数名称
    **取值范围**：
    不涉及
  {*}.[N].default
    object    **参数解释**：
    参数默认值，不指定时按默认值生效, 参数类型以实际返回为准，可能为integer,string或者boolean
    **取值范围**：
    不涉及
  {*}.[N].validAt
    string    **参数解释**：
    参数生效方式
    **取值范围**：
    - static：集群、节点池创建时生效，后续不可修改
    - immediately：集群、节点池运行中时可以修改，修改后生效
  {*}.[N].empty
    boolean    **参数解释**：
    配置项是否可以为空
    **取值范围**：
    - true：配置项为空时，不使用默认值，为空值
    - false：配置项为空时，使用默认值
  {*}.[N].schema
    string    **参数解释**：
    参数分类
    **取值范围**：
    不涉及
  {*}.[N].type
    string    **参数解释**：
    参数类型
    **取值范围**：
    - str: 数据类型为字符串
    - int: 数据类型为整型
    - float: 数据类型为浮点型
    - bool: 数据类型为布尔型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "eni": [
    {
      "default": 10,
      "empty": false,
      "name": "nic-minimum-target",
      "schema": "network",
      "type": "str",
      "validAt": "immediately"
    },
    {
      "default": 2,
      "empty": false,
      "name": "nic-warm-target",
      "schema": "network",
      "type": "str",
      "validAt": "immediately"
    }
  ],
  "kube-apiserver": [
    {
      "default": 300,
      "empty": true,
      "name": "default-not-ready-toleration-seconds",
      "schema": "kubernetes",
      "type": "int",
      "validAt": "immediately"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
