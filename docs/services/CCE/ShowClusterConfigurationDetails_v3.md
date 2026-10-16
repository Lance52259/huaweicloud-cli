# ShowClusterConfigurationDetails

该API用于查询CCE服务下指定集群支持配置的参数列表。


- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/configuration/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE ShowClusterConfigurationDetails/v3 --cli-profile=profileName --project_id=value --cluster_id=value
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
