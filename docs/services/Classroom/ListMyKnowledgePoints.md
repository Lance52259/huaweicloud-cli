# ListMyKnowledgePoints

获取自身习题知识点

- 云服务：Classroom（Classroom）
- 接口版本：v3
- 请求方式：`POST /v1/baseresource/extend-resource/knowledge-point/mine`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    optional    string    body    名称模糊查询
  --page_size
    optional    integer    body    每页数量
  --start_index
    optional    integer    body    起始页
```

## 请求示例

```bash
hcloud Classroom ListMyKnowledgePoints --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    知识点数量
  data.[N].id
    string    知识点id
  data.[N].name
    string    知识点名称
  data.[N].sequence
    integer    知识点顺序编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "id": "c93e5805e9b8423ea0d07b585b1d746f",
      "name": "knowledgePoint1",
      "sequence": 1
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CM.0003",
  "error_msg": "请求参数有误"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CM.0001",
  "error_msg": "请求被拒绝访问"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CM.0000",
  "error_msg": "服务内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
