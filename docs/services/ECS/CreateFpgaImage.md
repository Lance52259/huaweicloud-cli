# CreateFpgaImage

本接口用于创建FPGA镜像。当前仅支持创建能够加载到Xilinx VU9P芯片的镜像文件。

在创建FPGA镜像前，用户需要提供创建FPGA镜像所需的DCP（Design Checkpoint ）文件，并将该文件存放到OBS（Object Storage Service）桶中。

本接口在完成FPGA镜像的初始化操作后会首先为用户返回FPGA镜像ID，然后通过后端的AFS（Accelerated Engine Image Factory Service）构建集群完成DCP文件到FPGA镜像文件的生成，并将构建过程中产生的日志文件上传到用户OBS桶的指定目录。构建日志文件会按照“{FPGA镜像ID} log.tar”的格式命名，例如“4010a32c5c62bad9015c62dc2290002b log.tar”。

在创建过程中，FPGA镜像的状态会不断变化。当状态为active或error时，表示创建完成。

> 状态说明

	initialling：创建FPGA镜像任务初始化中；
	scheduling：FPGA镜像等待调度创建；
	creating：FPGA镜像正在创建中；
	active：FPGA镜像可以正常使用；
	error：FPGA镜像创建失败。

创建配额：单个租户一次最多只能创建一个FPGA镜像。当租户尝试同时创建多个FPGA镜像时，将创建失败。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/cloudservers/fpga_image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fpga_image.dcp_location
    required    string    body    DCP文件在OBS桶中的路径，格式为“桶名:文件名”，例如“obs-fpga:fpga-test-dcp.tar”。
    
    桶名的命名规则满足OBS的约束：
    
    - 由英文小写字母、数字以及特殊字符“.”、“-”组成。
    
    - 只能以数字或字母开头和结尾。
    
    - 长度3～63个字符。
    
    - 不能是ip地址。
    
    - 不能包含“..”、“.-”&nbsp;、“-.”字符串。
    
    文件名的命名规则如下：
    
    - 由英文大、小写字母，数字，中划线，下划线，斜杠，英文句号组成。
    
    - 不能以“/”开头。
    
    - 必须以“.tar”结尾。
    
    - 长度4～128个字符。
    
    如果文件名中包含目录结构，例如“vu9p/fpga-test-dcp.tar”，则每一级目录名需要满足以下规则：
    
    - 不能为空。
    
    - 不能以“.”开头或结尾。
  --fpga_image.name
    required    string    body    FPGA镜像的名称。
    
    取值范围：
    
    - 只能由英文字母、数字、下划线、中划线组成。
    
    - 长度1~64个字符。
  --fpga_image.description
    optional    string    body    FPGA镜像的描述信息，由中文汉字、中文句号、中文逗号、英文大小写字母、数字、中划线、下划线、英文句号、英文逗号、空格组成，长度0到255个字符。
  --fpga_image.log_directory
    optional    string    body    构建日志文件在上传到OBS桶（DCP文件所在的OBS桶）中时的目录路径，例如“vu9p/log”。当该字段不存在或为空时，默认与用户的DCP文件位于同一级目录下。
    
    命名规则如下：
    
    - 由英文大、小写字母，数字，中划线，下划线，斜杠，英文句号组成。
    
    - 不能以“/”开头或结尾。
    
    - 如果包含多级目录，则每一级目录名都不能为空，且不能以“.”开头或结尾。
    
    - 长度0～64个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS CreateFpgaImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS CreateFpgaImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "fpga_image": {
      "dcp_location": "obs-fpga:fpga-test-dcp.tar",
      "description": "fpga description",
      "log_directory": "vu9p/log",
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
hcloud ECS CreateFpgaImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  fpga_image.id
    string    FPGA镜像的ID。
  fpga_image.status
    string    FPGA镜像状态。取值如下：
    
    - initialling：表示创建FPGA镜像任务初始化中。
    
    - scheduling：表示等待调度创建。
    
    - creating：表示FPGA镜像正在创建中。
    
    - deleting：表示FPGA镜像正在删除中。
    
    - error：表示FPGA镜像创建失败。
    
    - active：表示FPGA镜像可以正常使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fpga_image": {
    "id": "4010a32c5c62bad9015c62dc2290002b",
    "status": "initialling"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
