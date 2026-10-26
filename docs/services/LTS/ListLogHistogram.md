# ListLogHistogram

查询关键词搜索条数

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/lts/keyword-count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    body    结束时间
  --group_id
    required    string    body    日志组ID
  --key_word
    required    string    body    关键词
  --start_time
    required    string    body    开始时间
  --step_interval
    required    integer    body    步长间隔
  --stream_id
    required    string    body    日志流ID
  --is_iterative
    optional    boolean    body    日志迭代查询，默认为false（不开启迭代），true为开启迭代。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LTS ListLogHistogram --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ListLogHistogram --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "value",
    "group_id": "value",
    "is_iterative": true,
    "key_word": "value",
    "start_time": "value",
    "step_interval": 1,
    "stream_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS ListLogHistogram --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"count\": 1,\n    \"histogram\"：\"[{\\\"num\\\":1,\\\"startTime\\\":1637821594579,\\\"endTime\\\":1637821595000}{\\\"num\\\":0,\\\"startTime\\\":1637821654000,\\\"endTime\\\":1637821654579}]\"\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.403",
  "error_msg": "projectId unsafe"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "Internal Server Error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
