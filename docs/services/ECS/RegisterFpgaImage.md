# RegisterFpgaImage

本接口用于注册FPGA镜像。

FPGA镜像是指用户开发的FPGA逻辑文件，通常也称为AEI（Accelerated Engine Image）。在注册FPGA镜像时，该逻辑文件需要存放在用户的OBS（Object Storage Service）桶中。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/fpga_image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fpga_image.location
    required    string    body    FPGA逻辑文件在OBS桶中的路径，格式为“桶名:文件名”，例如“obs-fpga:fpga.bin”。
    
    桶名的命名规则满足OBS的约束：
    
    - 由英文小写字母、数字以及特殊字符“.”、“-”组成。
    
    - 只能以数字或字母开头和结尾。
    
    - 长度3～63个字符。
    
    - 不能是ip地址。
    
    - 不能包含“..”、“.-”&nbsp;、“-.”字符串。
    
    文件名的命名规则如下：
    
    - 由英文大、小写字母，数字，中划线，下划线，斜杠，英文句号组成。
    
    - 必须以“.bin”或“xclbin”结尾。
    
    - 长度4～64个字符。
  --fpga_image.metadata.{*}
    required    string    body    FPGA镜像的元数据信息，要求是合法的JSON（JavaScript Object Notation）对象类型。
    
    metadata在进行JSON序列化后的字符个数不能超过1024。
  --fpga_image.name
    required    string    body    FPGA镜像的名称。
    
    取值范围：
    
    - 只能由英文字母、数字、下划线、中划线组成。
    
    - 长度1~64个字符。
  --fpga_image.description
    optional    string    body    FPGA镜像的描述信息，由中文汉字、中文句号、中文逗号、英文大小写字母、数字、中划线、下划线、英文句号、英文逗号、空格组成，长度0到255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS RegisterFpgaImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS RegisterFpgaImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "fpga_image": {
      "description": "fpga description",
      "location": "obs-fpga:fpga.bin",
      "metadata": {
        "{*}": "value"
      },
      "name": "fpga-image-test"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS RegisterFpgaImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fpga_image.id
    string    FPGA镜像的ID。
  fpga_image.status
    string    FPGA镜像的保存状态。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fpga_image": {
    "id": "4010a32c5c62bad9015c62dc2290002b",
    "status": "saving"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
