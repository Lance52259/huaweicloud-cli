# UpdateProgramVersion

更新项目空间的版本

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v4/programs/{{program_id}}/versions/{{program_version_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --program_id
    required    string    path    项目空间id
  --program_version_id
    required    string    path    项目空间版本id
  --begin_time
    optional    integer    body    版本结束时间,长整型时间戳
  --description
    optional    string    body    版本名称
  --end_time
    optional    integer    body    版本开始时间,长整型时间戳
  --program_version_name
    optional    string    body    版本名称
  --status_id
    optional    string    body    版本状态, 0 未开始，1 进行中，2已发布
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ProjectMan UpdateProgramVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateProgramVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "begin_time": 1639238400000,
    "description": "创建版本样例",
    "end_time": 1639238400000,
    "program_version_name": "创建版本样例",
    "status_id": "1"
  },
  "path": {
    "program_id": "value",
    "program_version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ProjectMan UpdateProgramVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  program_id
    string    项目空间id
  program_version_id
    string    空间版本id
  program_version_name
    string    版本名称
  created_time
    integer    版本创建时间,长整型时间戳
  updated_time
    integer    版本更新时间,长整型时间戳
  end_time
    integer    版本开始时间,长整型时间戳
  begin_time
    integer    版本结束时间,长整型时间戳
  description
    string    版本描述
  done_ratio
    string    版本完成度
  creator.user_id
    string    用户uuid
  creator.user_name
    string    用户名
  creator.nick_name
    string    昵称
  creator.domain_id
    string    租户uuid
  creator.domain_name
    string    租户名
  status.id
    string    状态id
  status.name
    string    状态id对应的值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "begin_time": 1639238400000,
  "created_time": 123456789,
  "creator": {
    "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
    "domain_name": "devcloud_test",
    "nick_name": "红海",
    "user_id": "0a938608ac00f2271f2ec01cccb94c19",
    "user_name": "Banna"
  },
  "description": "创建版本样例",
  "done_ratio": "20%",
  "end_time": 1639238400000,
  "program_id": "8a8220f4e57d41bc99b2def1cf00e15b",
  "program_version_id": "cd359c38bf324c36ac7304b46307f442",
  "program_version_name": "创建版本样例",
  "status": "string",
  "updated_time": 23456799
}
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
