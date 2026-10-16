# CreateJobGroup

创建构建任务分组

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/job/{{project_id}}/group/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    body    任务分组id
  --id
    optional    string    body    主键id
  --name
    optional    string    body    分组名称
  --parent_id
    optional    string    body    父分组id
  --project_id
    optional    string    body    CodeArts项目ID。获取方式请参考[获取CodeArts项目ID](https://support.huaweicloud.com/api-codeci/cloudbuild_03_0022.html)。
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild CreateJobGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild CreateJobGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "group_id": "value",
    "id": "value",
    "name": "value",
    "parent_id": "value",
    "project_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsBuild CreateJobGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].id
    string    主键id
  result.[N].name
    string    分组名称
  result.[N].project_id
    string    CodeArts项目ID。构建任务所在项目的ID。
  result.[N].parent_id
    string    父分组id
  result.[N].group_id
    string    任务分组id
  result.[N].domain_id
    string    租户id
  result.[N].ordinal
    string    分组的index
  result.[N].create_user
    string    创建者
  result.[N].update_user
    string    修改者
  result.[N].create_time
    string    创建时间
  result.[N].update_time
    string    修改时间
  result.[N].path_id
    string    分组地址id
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
  "result": [
    {
      "create_time": "2025-06-05T07:31:13+0800",
      "create_user": "test1",
      "domain_id": "60021bab32fd450aa2cb89226f425e06",
      "id": "70e158b6054e442893d7f5a79d34ce61",
      "name": "分组测试777",
      "ordinal": 2,
      "parent_id": "b13c933bbc6f4d09a98ef09e4cc07e17",
      "path_id": "b13c933bbc6f4d09a98ef09e4cc07e17.66936fb8ea74472dbe7b05a46a50e62c",
      "project_id": "923785f9674548259144259077bc6a98",
      "update_time": "2025-06-09T09:40:58+0800",
      "update_user": "test1"
    }
  ],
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
