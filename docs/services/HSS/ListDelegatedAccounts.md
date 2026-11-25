# ListDelegatedAccounts

查询已委托账号树形结构

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/setting/account/delegated-accounts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --refresh
    optional    boolean    query    **参数解释**:
    是否强制从organization同步组织信息
    **约束限制**:
    不涉及
    **取值范围**:
    - true：强制从organization同步组织信息
    - false：使用本地缓存的组织信息
    
    **默认取值**:
    false
```

## 请求示例

```bash
hcloud HSS ListDelegatedAccounts --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].parent_id
    string    **参数解释**
    父节点的ID
    **取值范围**
    字符长度1-64位
  data_list.[N].parent_name
    string    **参数解释**
    父节点名称
    **取值范围**
    字符长度0-64位
  data_list.[N].id
    string    **参数解释**
    账号ID
    **取值范围**
    字符长度1-64位
  data_list.[N].urn
    string    **参数解释**
    账号的统一资源名称
    **取值范围**
    字符长度0-2048位
  data_list.[N].name
    string    **参数解释**
    账号名称
    **取值范围**
    字符长度1-64位
  data_list.[N].org_type
    string    **参数解释**
    节点类型
    **取值范围**
    - unit：组织
    - account：账号
    - project：项目
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "id": "6a321faa6e6c4a18b5bf19dd954377b5",
      "name": "scc_test",
      "org_type": "account",
      "parent_id": "r-32rp34usb1n12d2sdk2cv2w7igod0lud",
      "parent_name": "scc_root",
      "urn": "organizations::6e5b687e10224a18af014e5d81bf9b3c:account:o-jbg8sokerqszi0zdo6vvaulwdsenonxz/6a321faa6e6c4a18b5bf19dd954377b5"
    }
  ],
  "total_num": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
