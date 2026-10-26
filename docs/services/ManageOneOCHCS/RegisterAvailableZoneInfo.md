# RegisterAvailableZoneInfo

用于给对接系统注册可用分区信息的接口。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/system/v1/available-zone/register`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --[N].availableZones.[N].az_id
    optional    string    body    可用分区ID，长度范围0~128字符。
  --[N].availableZones.[N].cloud_infra_id
    optional    string    body    云资源池id。长度范围0~64字符。
  --[N].availableZones.[N].extend_param
    optional    string    body    可用分区属性，长度范围0~512字符。
  --[N].availableZones.[N].name
    optional    string    body    可用分区名称，长度范围0~255字符，只能是中文、英文、中划线、下划线及.号组成。
  --[N].availableZones.[N].region_id
    optional    string    body    Region ID，长度范围0~32字符。
  --[N].availableZones.[N].status
    optional    string    body    可用分区状态：normal，正常，abnormal异常。
  --[N].availableZones.[N].type
    optional    string    body    可用分区类型：长度范围0~32字符。
  --[N].cloudInfraId
    optional    string    body    资源池的nativeId。
  --[N].regionId
    optional    string    body    地域的nativeId。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneOCHCS RegisterAvailableZoneInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneOCHCS RegisterAvailableZoneInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "availableZones": [
      {
        "az_id": "value",
        "cloud_infra_id": "value",
        "extend_param": "value",
        "name": "value",
        "region_id": "value",
        "status": "value",
        "type": "value"
      }
    ],
    "cloudInfraId": "value",
    "regionId": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneOCHCS RegisterAvailableZoneInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "success",
  "language": "en_us"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
