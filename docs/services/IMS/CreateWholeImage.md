# CreateWholeImage

使用云服务器或者云服务器备份制作整机镜像。作为异步接口，调用成功，只是说明后台收到了制作整机镜像的请求，镜像是否制作成功需要通过异步任务查询接口查询该任务的执行状态，具体请参考异步任务查询。

- 云服务：IMS（IMS）
- 接口版本：v2
- 请求方式：`POST /v1/cloudimages/wholeimages/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    镜像名称。
    名称的首尾字母不能为空格。
    名称的长度至为1～128位。
    名称包含以下4种字符：
    大写字母
    小写字母
    数字
    特殊字符包含-、.、_、空格和中文。
  --backup_id
    optional    string    body    使用云服务器备份创建整机镜像使用此参数且必填。
    如果使用ECS创建整机镜像，则该参数应传为instance_id。
    非必填的原因是需要兼容“使用备份创建整机镜像”和“使用弹性云服务器制作整机镜像”两种场景的body体。
  --description
    optional    string    body    镜像描述信息。
    支持字母、数字、中文等，不支持回车、<、 >，长度不能超过1024个字符。
  --enterprise_project_id
    optional    string    body    表示当前镜像所属的企业项目。取值为0或无该值，表示属于default企业项目。取值为UUID，表示属于该UUID对应的企业项目。关于企业项目ID的获取及企业项目特性的详细信息，请参考《企业管理用户指南》。
  --image_tags.[N].key
    optional    string    body    标签的键
  --image_tags.[N].value
    optional    string    body    标签的值
  --instance_id
    optional    string    body    弹性云服务器ID。使用弹性云服务器制作整机镜像时使用此参数且必填。
    如果使用备份创建整机镜像，该参数应换成backup_id。
    非必填的原因是需要兼容“使用备份创建整机镜像”和“使用弹性云服务器制作整机镜像”两种场景的body体。
  --max_ram
    optional    integer    body    表示镜像支持的最大内存，单位为MB，默认不设置。
  --min_ram
    optional    integer    body    表示镜像支持的最小内存，单位为MB，默认为0。
  --tags.[N]
    optional    array<string>    body    镜像标签列表。tags和image_tags只能使用一个。
  --vault_id
    optional    string    body    表示云服务器待加入的或已加入的存储库的ID。
    使用云服务器创建整机镜像的过程为：先创建一个备份，再将备份创建为整机镜像。如果这个备份为CBR，vault_id为必填项；如果备份为CSBS，vault_id参数可不填。
  --whole_image_type
    optional    string    body    使用备份创建整机镜像时，该字段区分是CBR服务的备份还是CSBS服务的备份，取值为：CBR/CSBS。
    使用ECS创建整机镜像时，该字段不填
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IMS CreateWholeImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IMS CreateWholeImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "backup_id": "string",
    "description": "弹性云服务器制作镜像",
    "enterprise_project_id": "string",
    "image_tags": [
      {
        "key": "key1",
        "value": "value"
      }
    ],
    "instance_id": "string",
    "max_ram": 0,
    "min_ram": 0,
    "name": "instance_whole_image",
    "tags": [
      {}
    ],
    "vault_id": "string",
    "whole_image_type": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IMS CreateWholeImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    异步任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "4010a32b5f909853015f90aaa24b0015"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
