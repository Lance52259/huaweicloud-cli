# CompareVersionXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation

compareVersion

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/common/api/XDMTeamAndTeamRoleRelation/compareVersion`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.basicVersion
    optional    string    body    基础版本号
  --params.correlationVersion
    optional    string    body    对比版本号
  --params.id
    optional    integer    body    历史版本对象ID
```

## 请求示例

1. 执行 `hcloud IDT CompareVersionXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT CompareVersionXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "basicVersion": "value",
      "correlationVersion": "value",
      "id": 1
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT CompareVersionXDmTeamAndTeamRoleRelationXdmTeamAndTeamRoleRelation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<object>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {}
]
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
