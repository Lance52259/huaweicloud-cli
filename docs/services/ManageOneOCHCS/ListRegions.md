# ListRegions

从系统中获取所有region信息列表。


- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/serviceaccess/v3.0/regions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    optional    string    query    根据Region名称过滤，长度范围0~512字符。
  --type
    optional    string    query    根据Region类型过滤，类型有：private_cloud、CRS和HWS。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListRegions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "records": [
    {
      "cloud_infras": [
        {
          "description": null,
          "id": "NFVI_xian-alpha-1",
          "name": "NFVI_xian-alpha-1",
          "services": [
            {
              "description": null,
              "id": "f0f3a2a3f6a5402c897608100056943b",
              "name": "fusionmanager",
              "type": "fusionmanager"
            },
            {
              "description": null,
              "id": "ae2142f4109e44148e86219636872d9d",
              "name": "nova_legacy",
              "type": "compute_legacy"
            }
          ],
          "type": "NFVI",
          "version": "V100R006C10"
        }
      ],
      "id": "xian-alpha-1",
      "locales": "{\"zh_cn\":\"alpha-1\",\"en_us\":\"xian-alpha-1\"}",
      "name": "xian-alpha-1",
      "type": "private_cloud"
    },
    {
      "cloud_infras": [
        {
          "description": null,
          "id": "NFVI_xian-alpha-2",
          "name": "NFVI_xian-alpha-2",
          "type": "NFVI",
          "version": "V100R006C10"
        }
      ],
      "id": "xian-alpha-2",
      "locales": "{\"zh_cn\":\"alpha-2\",\"en_us\":\"xian-alpha-2\"}",
      "name": "xian-alpha-2",
      "type": "private_cloud"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
