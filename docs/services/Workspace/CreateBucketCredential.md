# CreateBucketCredential

生成桶凭证信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/app-center/buckets/actions/create-credential`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --file_name
    required    string    body    文件完整名称,不允许包含如下字符:^;|~`{}[]<>。
```

## 请求示例

```bash
hcloud Workspace CreateBucketCredential --cli-profile=profileName --project_id=value --file_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_end_point
    string    访问的服务终端节点。
  bucket_name
    string    存放的桶名称。
  object_path
    string    OBS对象路径。
    注: path是对象在obs中的完整路径。
    例如桶存在如下目录结构的数据。
      Bucket:
        ├─dir1
        | ├─object1.txt
        | └─object2.txt
        └─object3.txt
    Object1的path: dir1/object1.txt
    Object2的path: dir1/object2.txt
    Object3的path: object3.txt
  policy.version
    string    版本号。
  policy.statement.effect
    string    状态(正常、禁用)：
    * 'Allow' - 允许
    * 'Deny' - 禁用
  policy.statement.action.[N]
    array<string>    可以进行操作的权限合集。
  policy.statement.resource.[N]
    array<string>    允许访问的资源。
  credential.access
    string    access key。
  credential.secret
    string    secret key。
  credential.security_token
    string    安全校验token。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bucket_name": "",
  "credential": {
    "access": "nvf***********390",
    "secret": "nvf***********390",
    "security_token": "nvf***********390"
  },
  "object_path": "app-file/xxxx.exe",
  "policy": {
    "statement": {
      "action": [
        "obs:object:PutObject"
      ],
      "effect": "Allow",
      "resource": [
        "obs:*:*:object:file/xxx.exe"
      ]
    },
    "version": "1.1"
  },
  "server_end_point": "obs.cn-north-xx.myhuaweicloud.com"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
