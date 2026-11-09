# ChangeDesktopToImage

桌面转镜像。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/desktops/desktop-to-image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ChangeDesktopToImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ChangeDesktopToImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desktop_id": "string",
    "enterprise_project_id": "string",
    "execute_sysprep": true,
    "image_description": "string",
    "image_name": "string",
    "image_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "is_clear_data": true,
    "max_ram": "string",
    "min_ram": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ChangeDesktopToImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
