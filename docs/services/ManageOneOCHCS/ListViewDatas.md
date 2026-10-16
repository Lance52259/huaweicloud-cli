# ListViewDatas

查询指定视图的数据。

- 云服务：ManageOneOCHCS（ManageOneOCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/tenant-resource/v1/instances/views/{{view-name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --view-name
    required    string    path    视图名称，和《资源北向模型》中的视图类型保持一致。
```

## 请求示例

```bash
hcloud ManageOneOCHCS ListViewDatas --cli-profile=profileName --view-name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "currentPage": 1,
  "objList": [
    {
      "cloud_vm_azoneId": 7497535235268295,
      "cloud_vm_bizRegionId": "rg001",
      "cloud_vm_bizRegionName": "rgn001",
      "cloud_vm_class_Name": "CLOUD_VM",
      "cloud_vm_floatingIp": "@127.0.0.1@",
      "cloud_vm_id": 473338841789182600,
      "cloud_vm_ironicFlag": "1",
      "cloud_vm_name": "allinonefm1",
      "cloud_vm_nativeId": "197f1cba-6c81-432e-88f5-0e44677fd5a3",
      "cloud_vm_physicalHostId": 1,
      "cloud_vm_privateIps": "@127.0.0.1@127.0.0.1@127.0.0.1@",
      "cloud_vm_projectId": "175c64763ae046dbb966f0993cf464a3",
      "cloud_vm_regionId": 1,
      "cloud_vm_regionName": "Global",
      "cloud_vm_resId": 6780848593168683000,
      "cloud_vm_status": "ACTIVE",
      "cloud_vm_tenantId": "1",
      "cloud_vm_tenantName": "ren",
      "id": 473338841789182600
    },
    {
      "cloud_vm_azoneId": 74975352352682940,
      "cloud_vm_bizRegionId": "rg001",
      "cloud_vm_bizRegionName": "rgn001",
      "cloud_vm_class_Name": "CLOUD_VM",
      "cloud_vm_floatingIp": "",
      "cloud_vm_id": 687871777642367900,
      "cloud_vm_name": "test",
      "cloud_vm_nativeId": "9b477304-05d6-401c-a8a6-c29652de58f5",
      "cloud_vm_privateIps": "@127.0.0.1@",
      "cloud_vm_projectId": "e3ba6fa6393e42d6afb45ff16fe90793",
      "cloud_vm_regionId": 1,
      "cloud_vm_regionName": "Global",
      "cloud_vm_resId": 274755011182970750,
      "cloud_vm_status": "ACTIVE",
      "cloud_vm_tenantId": "1",
      "id": 687871777642367900
    }
  ],
  "pageSize": 20,
  "totalNum": 21,
  "totalPageNo": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
