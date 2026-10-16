# ShowInspectPackagesInfo

查询服务巡检包信息

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /oc/fusioncare/v1/inspect-packages/info`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --regionName
    required    string    query    region 名称。
  --pageNo
    optional    string    query    每一页显示数量
  --pageSize
    optional    string    query    页数
```

## 请求示例

```bash
hcloud ManageOneOCHCS ShowInspectPackagesInfo --cli-profile=profileName --regionName=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "inspectionPackageInfo": [
    {
      "addTime": "202209161215",
      "cloudService": "ECS",
      "cloudServiceVersion": "8.1.0",
      "index": 1,
      "packageVersion": "202209161215",
      "regionId": "cn-region-1",
      "status": 1
    }
  ]
}
```

## 常见错误码

该云服务暂无内置错误码数据。
