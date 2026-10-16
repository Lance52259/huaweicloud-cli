# CreateDataspace

创建数据空间

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/dataspaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    **参数解释：**
    工作空间id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --dataspace_name
    required    string    body    数据空间名称
  --description
    required    string    body    描述
```

## 请求示例

```bash
hcloud SecMaster CreateDataspace/v1 --cli-profile=profileName --project_id=value --workspace_id=value --dataspace_name=value --description=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_by
    string    创建者
  create_time
    integer    创建时间
  dataspace_id
    string    工作空间ID
  dataspace_name
    string    工作空间名称
  dataspace_type
    string    数据空间类型；可选值：system-defined(系统预定义)、user-defined(用户自定义)
  description
    string    描述
  domain_id
    string    账号ID
  project_id
    string    项目ID
  region_id
    string    region ID
  update_by
    string    更新者
  update_time
    integer    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "create_time": 1584883694354,
  "dataspace_id": "a00106ba-bede-453c-8488-b60c70bd6aed",
  "dataspace_name": "dataspace-01",
  "dataspace_type": "system-defined",
  "description": "test dataspace",
  "domain_id": "0531ed520xxxxxxebedb6e57xxxxxxxx",
  "project_id": "2b31ed520xxxxxxebedb6e57xxxxxxxx",
  "region_id": "region_id",
  "update_by": "0642ed520xxxxxxebedb6e57xxxxxxxx",
  "update_time": 1584883694354
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
