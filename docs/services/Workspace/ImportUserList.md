# ImportUserList

该接口用于导入用户列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/users/desktop-users/action/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet_id
    optional    string    query    子网id。
  --vpc_id
    optional    string    query    虚拟私有云ID。
  --file
    optional    file    formData    导入用户文件。
```

## 请求示例

1. 执行 `hcloud Workspace ImportUserList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ImportUserList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud Workspace ImportUserList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    错误码。
  error_msg
    string    错误描述。
  error_detail
    string    错误详情。
  encoded_authorization_message
    string    加密后的详细拒绝原因，用户可以自行调用STS服务的decode-authorization-message接口进行解密。
  user_detail_list.[N].id
    string    用户id。
  user_detail_list.[N].user_name
    string    用户名。
  user_detail_list.[N].domain
    string    用户所属域，domain为空时，默认主域。
  user_detail_list.[N].user_email
    string    邮箱。
  user_detail_list.[N].permission_group
    string    权限组。
  user_detail_list.[N].desktop_name
    string    桌面名称。
  user_detail_list.[N].desktop_ip
    string    桌面ip。
  user_detail_list.[N].description
    string    描述。
  failed_detail_list.[N].id
    string    用户id。
  failed_detail_list.[N].user_name
    string    用户名。
  failed_detail_list.[N].domain
    string    用户所属域，domain为空时，默认主域。
  failed_detail_list.[N].user_email
    string    邮箱。
  failed_detail_list.[N].permission_group
    string    权限组。
  failed_detail_list.[N].desktop_name
    string    桌面名称。
  failed_detail_list.[N].desktop_ip
    string    桌面ip。
  failed_detail_list.[N].description
    string    描述。
  total_count
    integer    用户列表数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_detail_list": [
    {
      "desktop_name": "lzz3",
      "id": "4",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    }
  ],
  "total_count": 3,
  "user_detail_list": [
    {
      "desktop_name": "lzz",
      "id": "2",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    },
    {
      "desktop_name": "lzz2",
      "id": "3",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
