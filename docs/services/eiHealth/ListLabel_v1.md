# ListLabel

获取标签列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/labels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth ListLabel/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    标签列表个数
  labels.[N].id
    string    标签id
  labels.[N].name
    string    标签名称
  labels.[N].description
    string    标签描述
  labels.[N].creator
    string    标签创建者
  labels.[N].create_time
    string    标签创建时间
  labels.[N].update_time
    string    标签更新时间
  labels.[N].level
    integer    **参数解释**: 
    标签级别，用于前端颜色展示。  
    **约束限制**: 
    不涉及  
    **取值范围**: 
    不涉及
    **默认取值**: 
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "labels": [
    {
      "create_time": "2021-02-01T14:25:34.000+00:00",
      "creator": "user1",
      "description": "测试标签",
      "id": "id",
      "name": "label1",
      "update_time": "2021-02-01T14:25:34.000+00:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
