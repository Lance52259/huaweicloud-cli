# ShowTaskPathTree

获取任务的目录树

- 云服务：CodeArtsCheck（CodeArtsCheck）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/tasks/{{task_id}}/listpathtree`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    任务id
  --current_path
    optional    string    query    目录或文件的路径
  --limit
    optional    integer    query    每页显示的数量,每页最多显示1000条
  --offset
    optional    integer    query    分页索引，偏移量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsCheck ShowTaskPathTree --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsCheck ShowTaskPathTree --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "current_path": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsCheck ShowTaskPathTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  info.[N].file_name
    string    目录或文件名
  info.[N].file_path
    string    目录或文件路径
  info.[N].is_leaf
    boolean    是否为叶子节点，true是，false不是
  info.[N].checkbox_status
    string    屏蔽状态，包括unchecked(不屏蔽)、all(全屏蔽)、half(半屏蔽)
  total
    integer    数目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "info": [
    {
      "checkbox_status": "unchecked",
      "file_name": ".LAST_RELEASE",
      "file_path": ".LAST_RELEASE",
      "is_leaf": true
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CC.00000000",
  "error_msg": "网络繁忙，请稍后再试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
