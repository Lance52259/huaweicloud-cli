# ShowProjectDetailsAndStatus

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)查询项目详情与状态。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3-ext/projects/{{project_id}}`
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
hcloud IAM ShowProjectDetailsAndStatus/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  project.domain_id
    string    项目所属账号ID。
  project.is_domain
    boolean    false.
  project.parent_id
    string    如果查询自己创建的项目，则此处返回所属区域的项目ID。
    
    如果查询的是系统内置项目，如cn-north-4，则此处返回账号ID。
  project.name
    string    项目名称。
  project.description
    string    项目描述信息。
  project.id
    string    项目ID。
  project.enabled
    boolean    项目是否可用。
  project.status
    string    项目状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "project": {
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "name": "cn-north-1_IAMProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878",
    "status": "normal"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
