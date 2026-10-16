# NovaShowImageMetadata

获取指定镜像的扩展信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/images/{{image_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    镜像ID。
```

## 请求示例

```bash
hcloud ECS NovaShowImageMetadata --cli-profile=profileName --project_id=value --image_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata.{*}
    string    metadata键值对。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metadata": {
    "__image_location": "192.168.80.11:5080:pcsimsbeta:suse12.2-addx710-05-11",
    "__image_source_type": "uds",
    "__imagetype": "gold",
    "__isregistered": "true",
    "__os_bit": "64",
    "__os_type": "Suse",
    "__os_version": "Suse Linux Enterprise 12.2 64bit",
    "__platform": "Suse",
    "__support_o3s": "true",
    "virtual_env_type": "Ironic"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
