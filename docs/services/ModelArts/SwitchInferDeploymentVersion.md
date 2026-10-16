# SwitchInferDeploymentVersion

此接口用于将部署切换到指定版本，适用于需要在不同版本间进行切换以测试或回滚的场景。请求需包含有效的服务ID、部署ID及目标版本号，版本号必须是已发布的有效版本。用户必须具有对目标服务部署的管理权限，并且部署处于运行状态。切换成功后，部署将立即使用新的版本。若服务ID无效、部署ID无效、版本号不存在或用户无权限，则返回400 Bad Request或403 Forbidden；若部署状态不允许切换，则返回400 Bad Request。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/versions/{{version}}/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    **参数解释：**
    部署ID，在[添加部署](CreateInferDeployment.xml)时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其中deployment_id字段即为部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    部署ID。
    **默认取值：**
    不涉及。
  --service_id
    required    string    path    **参数解释：**
    服务ID，在创建服务时即可在返回体中获取，也可通过查询服务列表接口获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --version
    required    string    path    **参数解释：**
    目标版本
  --infer_name
    required    string    body    **参数解释：**
    部署ID。
  --service_id
    optional    string    body    **参数解释：**
    服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --target_deployment_version
    optional    string    body    **参数解释：**
    待切换的目标版本。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud ModelArts SwitchInferDeploymentVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts SwitchInferDeploymentVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "infer_name": "value",
    "service_id": "value",
    "target_deployment_version": "value"
  },
  "path": {
    "deployment_id": "value",
    "project_id": "value",
    "service_id": "value",
    "version": "value"
  }
}
```

```bash
hcloud ModelArts SwitchInferDeploymentVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    服务部署id
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "deployment_idxxxxxxxxxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
