# DeployApplication

本接口用于部署工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）的应用。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/envs/{{env_id}}/apps/{{app_id}}/deploy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    待部署应用的ID。
  --env_id
    required    string    path    运行服务ID。
  --version
    required    string    body    版本信息。
```

## 请求示例

```bash
hcloud iDME DeployApplication --cli-profile=profileName --project_id=value --app_id=value --env_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
