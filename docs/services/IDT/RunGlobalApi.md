# RunGlobalApi

该API用于管理数据实体/关系实体的全量API。

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/publicservices/rdm/basic/api/v1/api-explorer/global-api/{{entity_name}}/{{method}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    租户ID。
  --appName
    required    string    path    应用名称。
  --entity_name
    required    string    path    实体名称，包含数据实体和关系实体。 用户可在应用运行态下的“全量数据服务”中查看实体名称，具体操作请参见[查看API](https://support.huaweicloud.com/usermanual-idt/idt_usermanual_0246.html)。
  --method
    required    string    path    API名称，包含如下：
    
    - create：创建
    - batchCreate：批量创建
    - delete：删除
    - batchDelete：批量删除
    - logicalDelete：软删除
    - batchLogicalDelete：批量软删除
    - deleteByCondition：按条件删除
    - logicalDeleteByCondition：按条件软删除
    - update：更新
    - batchUpdate：批量更新
    - updateByCondition：按条件更新
    - Statistics：统计查询
    - count：获取记录总数
    - get：获取对象详细信息
    - batchGet：批量获取对象详细信息
    - save：保存
    - saveAll：全部保存
    - enable：生效
    - disable：失效
    - addTag：添加标签
    - queryTag：查询标签
    - removeTag：移除标签
    - statisticsHistoryData：统计历史数据
    - compareVersion：对比版本信息
    - batchAddChildNode：批量添加子项
    - batchRemoveChildNode：批量移除子项
    - getParent：获取父项
    - getAllParentList：获取所有父项
    - getRoot：获取根节点
    - refresh：刷新树形节点的全路径
    - generateBusinessCode：新增业务编码
    - updateState：设置状态
    - switchLifecycleTemplate：切换生命周期模板或状态
    - updateByAdmin：管理员更新对象指定属性
    - batchUpdateByAdmin：管理员批量更新指定属性
    - batchUpdateVersion：批量更新对象指定版本号
    - getVersionByMaster：获取对应版本信息
    - checkout：检出
    - batchCheckout：批量检出
    - undoCheckout：撤销检出
    - batchUndoCheckout：批量撤销检出
    - checkin：检入
    - batchCheckin：批量检入
    - revise：修订
    - batchRevise：批量修订
    - reviseAndUpdate：修订且更新
    - batchReviseAndUpdate：批量修订且更新
    - deleteLatestVersion：删除最新版本
    - logicalDeleteLatestVersion：软删除最新版本
    - deleteBranch：删除指定分支版本下所有小版本
    - logicalDeleteBranch：软删除指定分支版本下所有小版本
    - compareBusinessVersion：业务版本对比
    - undoCheckoutByAdmin：管理员撤销检出
    - batchUndoCheckoutByAdmin：管理员批量撤销检出
    - batchDeleteBranch：批量删除指定分支版本下所有小版本
    - batchLogicalDeleteBranch：批量软删除指定分支版本下所有小版本
    - checkoutAndUpdate：检出并更新
    - updateAndCheckin：更新并检入
    - batchCheckoutAndUpdate：批量检出并更新
    - batchUpdateAndCheckin：批量更新并检入
  --
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud IDT RunGlobalApi --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT RunGlobalApi --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "": "value"
  },
  "path": {
    "appName": "value",
    "entity_name": "value",
    "method": "value"
  }
}
```

```bash
hcloud IDT RunGlobalApi --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].result
    string    Result Sample
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "className": "Test021301",
      "createTime": "2023-04-12T11:07:14.071+0000",
      "creator": "XDM_Developer 93172bbfd0f64437956d4c9de9345386",
      "description": "desc",
      "id": "487700390251339776",
      "kiaguid": null,
      "lastUpdateTime": "2023-04-12T11:07:14.071+0000",
      "modifier": "XDM_Developer 93172bbfd0f64437956d4c9de9345386",
      "name": "name",
      "rdmDeleteFlag": 0,
      "rdmExtensionType": "Test021301",
      "rdmVersion": 1,
      "securityLevel": "internal",
      "tenant": {
        "className": "Tenant",
        "code": "basicTenant",
        "createTime": "2022-12-07T08:49:44.000+0000",
        "creator": "xdmAdmin",
        "dataSource": "DefaultDataSource",
        "description": "默认租户",
        "disableFlag": false,
        "id": "-1",
        "kiaguid": null,
        "lastUpdateTime": "2022-12-07T08:49:44.000+0000",
        "modifier": "xdmAdmin",
        "name": "basicTenant",
        "rdmDeleteFlag": 0,
        "rdmExtensionType": "Tenant",
        "rdmVersion": 1,
        "securityLevel": "internal",
        "tenant": null
      }
    }
  ],
  "errors": [],
  "result": "SUCCESS"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IIT.01401000",
  "error_msg": "Bad Request",
  "result": null,
  "trance_id": null
}
```

## 常见错误码

该云服务暂无内置错误码数据。
