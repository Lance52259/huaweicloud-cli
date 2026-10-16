# CreateRsuModel

调用此接口可创建RSU型号。

- 云服务：DRIS（DRIS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/rsu-models`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Domain-Id
    required    string    header    **参数说明**：租户ID，内部使用。
  --Instance-Id
    optional    string    header    "**参数说明**：实例ID。dris物理实例的唯一标识。获取方法参见[获取Instance-Id](https://support.huaweicloud.com/api-v2x/v2x_04_0030.html)。
    
    **取值范围**：仅支持数字，小写字母和横杠（-）的组合，长度36。"
  --name
    required    string    body    **参数说明**: RSU型号名称。
    
    **取值范围**：长度不低于1不超过64，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
  --description
    optional    string    body    **参数说明**: RSU型号的描述信息。
    
    **取值范围**：长度不低于1不超过128，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
  --manufacturer_name
    optional    string    body    **参数说明**: RSU的厂商名称。
    
    **取值范围**：长度不低于1不超过32，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
```

## 请求示例

1. 执行 `hcloud DRIS CreateRsuModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRIS CreateRsuModel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "manufacturer_name": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRIS CreateRsuModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  rsu_model_id
    string    **参数说明**：RSU型号ID，用于唯一标识一个RSU型号，在平台创建RSU型号后由平台分配获得。
    
    **取值范围**：长度不小于1不超过36，只允许字母、数字、连接符（-）的组合。
  name
    string    **参数说明**: RSU型号名称。
    
    **取值范围**：长度不低于1不超过64，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
  manufacturer_name
    string    **参数说明**: RSU的厂商名称。
    
    **取值范围**：长度不低于1不超过32，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
  description
    string    **参数说明**: RSU型号的描述信息。
    
    **取值范围**：长度不低于1不超过128，只允许中文、字母、数字、下划线（_）、问号（?）、反引号（'）、井号（#）、左小括号（(）、右小括号（)）、点（.）、逗号（,）、与（&）、百分号（%）、At（@）、感叹号（!）、连接符（-）的组合。
  last_modified_time
    string    **参数说明**: RSU型号更新的时间。
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
    
    例如：2020-12-07T01:32:17Z
  created_time
    string    **参数说明**: 在平台创建RSU型号的时间。
    
    格式：yyyy-MM-dd'T'HH:mm:ss'Z'
    
    例如：2020-12-07T01:32:17Z
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_time": "2020-12-07T01:32:17Z",
  "description": "excellent",
  "manufacturer_name": "ABC",
  "name": "RSU001",
  "rsu_model_id": "5ba24f5ebbe8f56f5a14f605"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
