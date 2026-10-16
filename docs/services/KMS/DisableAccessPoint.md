# DisableAccessPoint

禁用接入点

- 云服务：KMS（KMS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/kms/access-points/{{access_point_id}}/disable`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --access_point_id
    required    string    path    **参数解释：**
    接入点ID。
    **约束限制：**
    不涉及
    **取值范围：**
    UUID格式，字符长度36-36。
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud KMS DisableAccessPoint --cli-profile=profileName --project_id=value --access_point_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
