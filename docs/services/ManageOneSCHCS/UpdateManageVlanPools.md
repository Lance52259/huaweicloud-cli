# UpdateManageVlanPools

设置DVS下的管理VLAN信息。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/manage-vlanpools`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --dvs_urn
    required    string    body    DVS标识。
  --manage_vlanpools.[N].end
    optional    integer    body    结束VLAN ID。
  --manage_vlanpools.[N].start
    optional    integer    body    起始VLAN ID。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateManageVlanPools --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateManageVlanPools --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "dvs_urn": "value",
    "manage_vlanpools": [
      {
        "end": 1,
        "start": 1
      }
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateManageVlanPools --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务暂无内置错误码数据。
