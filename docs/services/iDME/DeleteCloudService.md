# DeleteCloudService

本接口用于删除工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）实例。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/{{service_type}}/instances/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    待删除的实例ID。
  --service_type
    required    string    path    iDME服务的类型。
    
    说明：目前仅支持删除CLOUD_LINK按需资源
    
    示例：CLOUD_LINKX
```

## 请求示例

```bash
hcloud iDME DeleteCloudService --cli-profile=profileName --project_id=value --instance_id=value --service_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
