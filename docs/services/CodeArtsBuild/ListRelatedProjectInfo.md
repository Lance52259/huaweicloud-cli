# ListRelatedProjectInfo

获取项目列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/domain/project/related-page`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page_no
    optional    integer    query    分页页码，表示从此页开始查询， page大于等于1
  --page_size
    optional    integer    query    每页显示的条目数量，page_size小于等于100
  --search
    optional    string    query    搜索内容
```

## 请求示例

```bash
hcloud CodeArtsBuild ListRelatedProjectInfo --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.total
    number    总数
  result.project_info_list.[N].identifier
    string    唯一标识
  result.project_info_list.[N].name
    string    项目名
  result.project_info_list.[N].author_id
    string    用户ID
  result.project_info_list.[N].status
    integer    状态
  result.project_info_list.[N].author_domain_id
    string    项目创建者租户ID
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "project_info_list": [
      {
        "author_domain_id": "60021bab32fd450aa2cb89226f425e06",
        "author_id": "4105.0",
        "identifier": "32f28c61a5c24688be80294a06f844b2",
        "name": "CodeCIServer",
        "status": 1
      }
    ],
    "total": 1
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
