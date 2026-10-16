# ChangeDesktopToImage

桌面转镜像。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/desktop-to-image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    body    用于制作镜像的云桌面的InstanceID。
  --image_name
    required    string    body    镜像名称。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目。取值为UUID，表示属于该UUID对应的企业项目。
  --execute_sysprep
    optional    boolean    body    是否执行系统封装步骤。
  --image_description
    optional    string    body    镜像描述信息。
  --image_tags.[N].key
    optional    string    body    标签的键。
  --image_tags.[N].value
    optional    string    body    标签的值。
  --is_clear_data
    optional    boolean    body    当不封装镜像时,用此字段来区分是否删除用户信息，默认为false。不删除用户信息：false，删除用户信息：true。
  --max_ram
    optional    string    body    表示镜像支持的最大内存，单位为MB。
  --min_ram
    optional    string    body    表示镜像支持的最小内存，单位为MB，默认为0，表示不受限制。
```

## 请求示例

1. 执行 `hcloud Workspace ChangeDesktopToImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeDesktopToImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "desktop_id": "value",
    "enterprise_project_id": "value",
    "execute_sysprep": true,
    "image_description": "value",
    "image_name": "value",
    "image_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "is_clear_data": true,
    "max_ram": "value",
    "min_ram": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ChangeDesktopToImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    桌面转镜像任务id。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
