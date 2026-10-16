# ShowImageUploadCommand

获取镜像上传指令，上传的镜像是“镜像仓接入功能”和“镜像仓扫描功能”需要的组件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/registries/image-upload-command`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --namespace
    required    string    query    **参数解释**：
    镜像仓项目,用来指定扫描组件要上传到的镜像仓目录。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
  --password
    required    string    query    **参数解释**：
    用于登录镜像仓的密码。仅用于生成命令，HSS服务不会存储您的镜像仓密码。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
  --registry_addr
    required    string    query    **参数解释**：
    镜像仓地址
    **约束限制**：
    网址/IP:端口。如：myharbor.com。
    **取值范围**：
    字符长度1-256位
    
    **默认取值**：
    不涉及
  --username
    required    string    query    **参数解释**：
    用于登录镜像仓的用户名。
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ShowImageUploadCommand --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowImageUploadCommand --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "namespace": "value",
    "password": "value",
    "registry_addr": "value",
    "username": "value"
  }
}
```

```bash
hcloud HSS ShowImageUploadCommand --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  image_command
    string    **参数解释**：
    上传镜像指令
    **取值范围**：
    字符长度1-1024位
  images_download_url
    string    **参数解释**：
    镜像下载链接
    **取值范围**：
    字符长度1-256位
  swr_image_pull_command
    string    **参数解释**：
    SWR镜像获取指令
    **取值范围**：
    字符长度1-1024位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_command": "docker load xxx",
  "images_download_url": "https://xxx.zip",
  "swr_image_pull_command": "docker pull xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
