# KeystoneUpdateProject

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改项目信息。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PATCH /v3/projects/{{project_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --project.description
    optional    string    body    项目描述，长度小于等于255字符。“name”与"description"至少填写一个。
  --project.name
    optional    string    body    项目名称，必须以存在的"区域ID_"开头，长度小于等于64字符。项目所属区域不能改变，即原项目名为“cn-north-1_IAMProject”时，新项目名只能以“cn-north-1_”开头。“name”与"description"至少填写一个。
```

## 请求示例

```bash
hcloud IAM KeystoneUpdateProject/v3 --cli-profile=profileName --project_id=value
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
  project.extra
    object    项目的其他信息。
  project.links.self
    string    资源链接地址。
  project.enabled
    boolean    项目是否可用。
  project.id
    string    项目ID。
  project.parent_id
    string    区域对应的项目ID，例如区域“华北-北京一”区域对应的项目ID为：04dd42abe48026ad2fa3c01ad7fa.....。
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
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "enabled": true,
    "extra": {},
    "id": "07707ab14980265e2f5fc003a021bbc3",
    "is_domain": false,
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/projects/07707ab14980265e2f5fc003a021bbc3"
    },
    "name": "cn-north-1_IAMNewProject",
    "parent_id": "aa2d97d7e62c4b7da3ffdfc11551f878"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
