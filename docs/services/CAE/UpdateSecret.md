# UpdateSecret

修改用户已在DEW服务上注册的凭据版本。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/cae/dew-secrets/{{secret_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --secret_id
    required    string    path    凭据ID。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    资源种类。
  --spec.name
    required    string    body    凭证名字。
  --spec.version_id
    required    string    body    当前使用的凭证版本号。
```

## 请求示例

1. 执行 `hcloud CAE UpdateSecret --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE UpdateSecret --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "kind": "value",
    "spec": {
      "name": "value",
      "version_id": "value"
    }
  },
  "path": {
    "project_id": "value",
    "secret_id": "value"
  }
}
```

```bash
hcloud CAE UpdateSecret --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    资源种类。
  spec.id
    string    凭据ID
  spec.name
    string    凭证名字。
  spec.if_update_available
    boolean    当前凭据是否有更新版本。
  spec.secret_status
    string    凭据在DEW的状态。
  spec.status
    string    凭据在CAE使用状态。
  spec.version_id
    string    当前使用的凭证版本号。
  spec.modified_time
    integer    当前版本凭证在dew的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_version": "v1",
  "kind": "Secret",
  "spec": {
    "id": "xxx",
    "if_update_available": true,
    "modified_time": 1706062589000,
    "name": "password",
    "secret_status": "normal",
    "status": "free",
    "version_id": "v1"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
