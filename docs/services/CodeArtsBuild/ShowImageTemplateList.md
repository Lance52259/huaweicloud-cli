# ShowImageTemplateList

获取镜像模板列表

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/image/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowImageTemplateList --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.image_templates.[N].image_id
    string    镜像模版ID
  result.image_templates.[N].organization
    string    swr镜像组织
  result.image_templates.[N].image_name
    string    镜像名
  result.image_templates.[N].image_label
    string    镜像label
  result.image_templates.[N].base_image
    string    操作系统
  result.image_templates.[N].title
    string    镜像标题
  result.image_templates.[N].description
    string    镜像描述
  result.image_templates.[N].create_time
    string    镜像创建日期
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "error_message",
  "result": {
    "image_templates": [
      {
        "base_image": "centos",
        "create_time": "2021-08-17T00:00:00Z",
        "description": "This base image is based on CentOS 7 and is used for ARM builds. It has the following tools installed: OpenJDK 1.8.0_40, Maven 3.5.3, Ant 1.10.3, Git, Wget, zip, unzip, bzip2, GCC, Make, and CMake.",
        "image_id": "e1579739-cd2e-11e9-b7c2-286ed489051f",
        "image_label": "arm-centos7-base-1.0.1",
        "image_name": "special_base_image",
        "organization": "codeci",
        "title": "CentOS 7-based arm Base Image"
      }
    ]
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
