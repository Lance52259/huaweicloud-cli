# KeystoneShowProject

该接口可以用于查询项目详情。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3/projects/{{project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud IAM KeystoneShowProject/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project.is_domain
    boolean    false.
  project.description
    string    项目描述信息。
  project.links.self
    string    资源链接地址。
  project.links.previous
    string    前一邻接资源链接地址。
  project.links.next
    string    后一邻接资源链接地址。
  project.enabled
    boolean    项目是否可用。
  project.id
    string    项目ID。
  project.parent_id
    string    如果查询自己创建的项目，则此处返回所属区域的项目ID。
    
    如果查询的是系统内置项目，如cn-north-4，则此处返回账号ID。
  project.domain_id
    string    项目所属账号ID。
  project.name
    string    项目名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project": {
    "description": "",
    "domain_id": "44c0781c83484eb9a4a5d4d233522cea",
    "enabled": true,
    "id": "2e93d63d8d2249f5a4ac5e2c78586a6e",
    "is_domain": false,
    "links": {
      "next": null,
      "previous": null,
      "self": "https://iam.myhuaweicloud.com/v3/projects/2e93d63d8d2249f5a4ac5e2c78586a6e"
    },
    "name": "MOS",
    "parent_id": "44c0781c83484eb9a4a5d4d233522cea"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
