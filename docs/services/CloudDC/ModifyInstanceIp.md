# ModifyInstanceIp

用户可选择指定的 iMetal 实例，修改ip。

接口约束：iMetal 实例处于就绪状态（已调测成功）或修改ip失败同时为下电状态。

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{id}}/ip`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    imetal instance id
  --nics.[N].ip_address
    optional    string    body    创建网卡指定静态IP，批量安装时，该参数不生效。不填或空字符串，默认在子网（subnet）中自动分配一个未使用的IP作网卡的IP地址。若指定IP地址，该IP地址必须在子网（subnet）对应的网段内，且未被使用。
  --nics.[N].subnet_id
    optional    string    body    创建网卡所属 CloudDCN 子网 ID，可通过 CloudDCN API 查询：https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html。
  --vpc_id
    optional    string    body    创建网卡所属的 VPC ID，可通过 VPC API 查询：https://support.huaweicloud.com/api-vpc/vpc_api01_0003.html。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CloudDC ModifyInstanceIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ModifyInstanceIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "192.168.0.1",
        "subnet_id": "894f69c6-a1a3-4606-ab33-cc11ff7cd11a"
      }
    ],
    "vpc_id": "4cba9711-2f53-4300-a52e-2442773acaac"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudDC ModifyInstanceIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
