# CreateIpGroup

创建IP地址组。
该接口属于异步接口，会先返回一个IP地址组ID，但后台的创建任务仍在执行；可以使用查询IP地址组详情接口查询状态，当IP地址组状态为ACTIVE时，表示IP地址组创建完成。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/ip-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ip_group.name
    required    string    body    IP地址组名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
  --ip_group.description
    optional    string    body    IP地址组的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --ip_group.ip_list.[N].cidr
    optional    string    body    IP地址组中的IP网段，cidr格式。
  --ip_group.ip_list.[N].description
    optional    string    body    IP地址组中的IP网段描述，取值范围：0~255个字符之间，禁止输入字符：<>。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GA CreateIpGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GA CreateIpGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ip_group": {
      "description": "ip-group description",
      "ip_list": [
        {
          "cidr": "127.0.0.0/24",
          "description": "cidr description"
        }
      ],
      "name": "ip-group-name"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GA CreateIpGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求ID。
  ip_group.id
    string    IP地址组ID。
  ip_group.name
    string    IP地址组名称。
  ip_group.description
    string    IP地址组描述。
  ip_group.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  ip_group.ip_list.[N].cidr
    string    IP地址组中的IP网段，cidr格式。
  ip_group.ip_list.[N].description
    string    IP地址组中的IP网段描述。
  ip_group.ip_list.[N].created_at
    string    创建时间。
  ip_group.associated_listeners.[N].listener_id
    string    监听器ID。
  ip_group.associated_listeners.[N].type
    string    访问控制策略类型,即黑名单还是白名单, 取值：
    - BLACK：黑名单
    - WHITE：白名单
  ip_group.created_at
    string    创建时间。
  ip_group.updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "ip_group": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
