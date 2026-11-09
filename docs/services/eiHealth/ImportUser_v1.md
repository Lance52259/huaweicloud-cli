# ImportUser

导入用户

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/users/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --iam_user_id
    required    string    body    IAM用户id
  --role
    required    string    body    角色类型：管理员(ADMIN)、操作者(OPERATOR)
  --settings.cpu_quota
    optional    integer    body    作业的CPU资源配额，单位核
  --settings.job_quota
    optional    integer    body    允许同时运行的作业数
  --settings.job_timeout
    optional    integer    body    作业执行超时时长，单位天
  --settings.mem_quota
    optional    integer    body    作业的内存资源配额，单位GB
  --settings.projects_per_user
    optional    integer    body    用户可创建项目数配额
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth ImportUser/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth ImportUser/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "iam_user_id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488",
    "role": "ADMIN",
    "settings": {
      "cpu_quota": 50,
      "job_quota": 10,
      "job_timeout": 1,
      "mem_quota": 128,
      "projects_per_user": 2
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth ImportUser/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    用户id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "id": "18c10a09-65d5-4fe8-8337-4ce5570b8a4b"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
