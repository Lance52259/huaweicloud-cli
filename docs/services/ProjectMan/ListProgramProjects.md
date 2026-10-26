# ListProgramProjects

查询项目空间下项目列表

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/programs/{{program_id}}/projects`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id（提出或归属），32位的uuid
  --limit
    optional    integer    query    条数，最小1条，最大100条,
  --offset
    optional    integer    query    偏移量，从0 开始
  --project_type
    optional    string    query    查询项目类型  scrum或xboard（看板）
  --search
    optional    string    query    模糊查询项目名称或者描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan ListProgramProjects --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan ListProgramProjects --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "program_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "project_type": "value",
    "search": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan ListProgramProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  projects.[N].project_num_id
    integer    devcloud项目的数字id
  projects.[N].project_id
    string    devcloud项目的32位id
  projects.[N].name
    string    项目名称
  projects.[N].description
    string    项目描述
  projects.[N].created_time
    integer    项目创建时间
  projects.[N].updated_time
    integer    项目更新时间
  projects.[N].project_code
    string    项目代号
  projects.[N].region
    string    区域region
  projects.[N].is_archived
    boolean    是否归档
  projects.[N].type
    string    项目类型
  projects.[N].creator.gender
    string    性别
  projects.[N].creator.user_id
    string    用户uuid
  projects.[N].creator.user_name
    string    用户名
  projects.[N].creator.nick_name
    string    昵称
  projects.[N].creator.domain_id
    string    租户uuid
  projects.[N].creator.domain_name
    string    租户名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
