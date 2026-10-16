# SubscribeImage

订阅镜像

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/images/subscribe`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --asset_id
    required    string    body    镜像资产ID
  --version
    required    string    body    镜像资产版本
```

## 请求示例

```bash
hcloud eiHealth SubscribeImage/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --asset_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    镜像id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "fce1376b-72f9-4d15-9f95-9b533cb96fda"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
