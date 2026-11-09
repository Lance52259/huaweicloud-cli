# UpdatePipeIndex

修改索引

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/pipes/{{pipe_id}}/index`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pipe_id
    required    string    path    管道ID
  --workspace_id
    required    string    path    工作空间ID
  --pipe_id
    required    string    body    数据管道ID
  --status
    required    string    body    索引状态；open 开启，closed 关闭
  --timestamp_field
    required    string    body    时间戳字段名称
  --mapping.{*}.is_chinese_exist
    optional    boolean    body    是否包含中文
  --mapping.{*}.type
    optional    string    body    **参数解释**:
    字段类型
    - text 全文索引字段
    - keyword 关键字类型，适用于精确匹配
    - long 长整型
    - integer 整型
    - double 双精度浮点数
    - float 单精度浮点数
    - date 日期类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - text
    - keyword
    - long
    - integer
    - double
    - float
    - date
    
    **默认值**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster UpdatePipeIndex/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster UpdatePipeIndex/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "mapping": {
      "{*}": {
        "is_chinese_exist": true,
        "type": "text"
      }
    },
    "pipe_id": "string",
    "status": "open",
    "timestamp_field": "string"
  },
  "path": {
    "pipe_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster UpdatePipeIndex/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mapping.{*}.is_chinese_exist
    boolean    是否包含中文
  mapping.{*}.type
    string    **参数解释**:
    字段类型
    - text 全文索引字段
    - keyword 关键字类型，适用于精确匹配
    - long 长整型
    - integer 整型
    - double 双精度浮点数
    - float 单精度浮点数
    - date 日期类型
    
    **约束限制**
    不涉及
    **取值范围**:
    - text
    - keyword
    - long
    - integer
    - double
    - float
    - date
    
    **默认值**
    不涉及
  pipe_id
    string    数据管道ID
  status
    string    索引状态；open 开启，closed 关闭
  timestamp_field
    string    时间戳字段名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "mapping": {
    "key1": {
      "type": "keyword"
    },
    "key2": {
      "properties": {
        "key3": {
          "is_chinese_exist": true,
          "type": "text"
        },
        "key4": {
          "type": "long"
        }
      }
    }
  },
  "pipe_id": "b22106ba-bede-453c-8488-b60c70bd6aed",
  "status": "closed",
  "timestamp_field": "timestamp"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
