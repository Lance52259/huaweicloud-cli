# ListInvoices

Partners can query the invoice list.


Log in to Partner Center, and choose  **Financial Information**  \>  **Invoices**  in the left navigation pane. The invoice list is displayed.

- Service: BSSINTL (BSSINTL)
- API Version: v2
- Request: `GET /v1.0/{{domain_id}}/payments/intl-invoices`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Customer account ID.
  --end_time
    required    string    query    Invoice application end time UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, for example, 2019-05-06T08:05:01Z.
  --limit
    required    integer    query    Number of records displayed per page.
  --offset
    required    integer    query    Page number.
  --start_time
    required    string    query    Invoice application start time UTC time in "yyyy-MM-dd'T'HH:mm:ss'Z'" format, for example, 2019-05-06T08:05:01Z.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BSSINTL ListInvoices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BSSINTL ListInvoices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BSSINTL ListInvoices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of records. This parameter is returned only when the query is successful.
  invoices.[N].requestId
    string    Request ID
  invoices.[N].cancelReason
    string    Rejection reason
  invoices.[N].titleType
    integer    Title type 0: Individual customer1: Corporate customer
  invoices.[N].channelType
    integer    Channel type 0: HUAWEI CLOUD
  invoices.[N].invoiceType
    integer    Invoice type 0: Special VAT invoice1: General VAT invoice
  invoices.[N].invoiceTitle
    string    Invoice title
  invoices.[N].invoiceAmount
    number    Invoiced amount (USD)
  invoices.[N].invoiceMethod
    integer    Invoicing method 0: Invoicing by bill1: Invoicing by payment2: Invoicing by order
  invoices.[N].invoiceClass
    integer    Invoice type 0: Tax invoice1: Business invoice
  invoices.[N].invoiceState
    integer    Invoicing state 0: Draft1: Waiting for the first trial4: Waiting for the export invoice file5: Waiting for the invoice file backfile6: Waiting for the mail confirmation7: Waiting for receipt confirmation8: Complete9: Refunded11: Waiting for rebut audit13: Invoice return audit14: Waiting return cis notify15: Invoice return failed
  invoices.[N].applyOpera
    string    Invoice applicant
  invoices.[N].addressInfo.address
    string    Recipient address
  invoices.[N].addressInfo.recipients
    string    Recipient
  invoices.[N].addressInfo.zipCode
    string    Post code of the recipient address
  invoices.[N].addressInfo.mobilePhone
    string    Recipient mobile number
  invoices.[N].applyTime
    string    Application time (UTC time)
  invoices.[N].invoiceMode
    string    Invoice type 0: Paper invoice
  invoices.[N].email
    string    Email receiving the electronic invoice
  invoices.[N].requestMode
    string    Application type 0: Invoice creation application1: Invoice return application2: Invoice change application
  invoices.[N].srcRequestId
    string    Original application ID when the invoice is returned
  invoices.[N].salesId
    string    Signing entity ID
  invoices.[N].invoiceNo
    string    Invoice number
  invoices.[N].tradeType
    integer    Transaction type 3: Settlement by credit card4: Settlement by billing5: Invoicing by payment6: BP settle by billing7: Invoicing by recharge8: Order payment online10: Invoicing by refund
  invoices.[N].billCycle
    string    Billing cycle
  invoices.[N].taxList.[N].taxClass
    string    Tax type VATISSWHTGST
  invoices.[N].taxList.[N].taxRate
    string    Tax rate
  invoices.[N].taxList.[N].subTaxClass
    string    Tax subtype PISCOFINSCGSTSGSTIGSTISSWHTVAT
  invoices.[N].taxList.[N].taxAmount
    number    Tax amount Unit: USD ($)
  invoices.[N].taxList.[N].taxVisibleFlag
    string    Display or not. Y: displayed N: not displayed
  invoices.[N].taxList.[N].taxAccountingFlag
    string    Booked or not. Y: booked N: not booked
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
