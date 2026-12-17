(() => {
const st={reads:12,writes:0,fetches:4821,marks:0,seqReads:0,idxReads:1204,inserts:0,updates:0,deletes:0};
const tx=(active=false,dirty=false)=>({active,dirty,ddl:false,started:new Date().toISOString()});
const profiles=[['p1','Склад — разработка','dev',false],['p2','Склад — тест','test',false],['p3','Бухгалтерия','prod',true],['p4','Архив 2019','dev',true],['p5','Витрина отчётов','test',false]]
 .map(([id,name,env,readOnly])=>({id,name,host:'db.example',port:3050,database:'demo',user:'SYSDBA',role:'',charset:'UTF8',env,readOnly,tx:{},hasPassword:true}));
const T=['CATEGORY','CUSTOMER','CUSTOMER_ADDRESS','DELIVERY','EMPLOYEE','GOODS','GOODS_PRICE','INVOICE','INVOICE_LINE','PAYMENT','STOCK','STOCK_MOVE','SUPPLIER','WAREHOUSE'];
const it=(name,o={})=>({name,system:false,inactive:false,detail:'',...o});
const groups=[
 ['domain','Домены',['D_AMOUNT','D_CODE','D_DATE','D_NAME','D_PRICE'].map(n=>it(n))],
 ['table','Таблицы',T.map(n=>it(n))],['view','Представления',['V_BALANCE','V_STOCK_NOW'].map(n=>it(n))],
 ['procedure','Процедуры',['P_CLOSE_PERIOD','P_RECALC_STOCK','P_RESERVE'].map(n=>it(n))],
 ['function','Функции',['F_VAT'].map(n=>it(n))],
 ['package','Пакеты',[it('PKG_REPORTS',{members:[{kind:'procedure',name:'SALES',private:false}]})]],
 ['trigger','Триггеры',[it('INVOICE_BI'),it('INVOICE_LINE_AIUD'),it('STOCK_BU',{inactive:true})]],
 ['sequence','Последовательности',['GEN_INVOICE','GEN_GOODS'].map(n=>it(n))],['exception','Исключения',['E_NO_STOCK'].map(n=>it(n))],
 ['index','Индексы',['IDX_INVOICE_DATE'].map(n=>it(n))],['role','Роли',['MANAGER'].map(n=>it(n))]
].map(([kind,title,items])=>({kind,title,items}));
const types=[['ID','BIGINT','',1],['DOC_DATE','DATE','D_DATE',1],['DOC_NUM','VARCHAR','D_CODE',1,20],['CUSTOMER_ID','BIGINT','',1],['WAREHOUSE_ID','INTEGER','',1],['AMOUNT','NUMERIC','D_AMOUNT',1],['DISCOUNT','NUMERIC','',0],['IS_PAID','BOOLEAN','',1],['PAID_AT','TIMESTAMP','',0],['COMMENT','BLOB','',0],['CREATED_BY','VARCHAR','',0,31]];
const spec=(n,l)=>({name:n,length:l||0,precision:n==='NUMERIC'?15:0,scale:n==='NUMERIC'?2:0,subType:n==='BLOB'?'TEXT':'',segment:0,charset:''});
const table={name:'INVOICE',temporary:'',columns:types.map(([n,t,d,nn,l])=>({name:n,origName:n,domain:d,type:spec(t,l),collation:'',notNull:!!nn,default:n==='IS_PAID'?'FALSE':'',computed:'',description:{AMOUNT:'Сумма с НДС',DOC_NUM:'Номер накладной',PAID_AT:'Когда оплачена'}[n]||''})),
 primaryKey:{name:'PK_INVOICE',columns:['ID']},uniques:[],foreignKeys:[{name:'FK_INVOICE_CUSTOMER',columns:['CUSTOMER_ID'],refTable:'CUSTOMER',refColumns:['ID'],onUpdate:'',onDelete:''}],checks:[],indices:[{name:'IDX_INVOICE_DATE',unique:false,descending:false,active:true,columns:['DOC_DATE'],expression:'',condition:'',description:''}],description:'Расходные накладные'};
const details={kind:'table',name:'INVOICE',description:'',fields:types.map(([n,t,d,nn],i)=>({position:i,name:n,type:t,domain:d,notNull:!!nn,default:'',computed:'',identity:'',collation:'',description:''})),keys:[{name:'PK_INVOICE',kind:'PRIMARY KEY',fields:'ID'}],indices:[{name:'IDX_INVOICE_DATE',active:true,unique:false,fields:'DOC_DATE',statistics:.002}],triggers:[{name:'INVOICE_BI',type:'BEFORE INSERT',phase:'BEFORE',events:['INSERT'],position:0,active:true,description:''}]};
const cust=['ООО «Ромашка»','ИП Соколов','АО «Вектор»','ООО «Северный ветер»','ЗАО «Меридиан»'];
const cols=[['ID','BIGINT'],['DOC_DATE','DATE'],['DOC_NUM','VARCHAR(20)'],['CUSTOMER','VARCHAR(80)'],['AMOUNT','NUMERIC(15,2)'],['DISCOUNT','NUMERIC(5,2)'],['IS_PAID','BOOLEAN'],['PAID_AT','TIMESTAMP']].map(([name,type])=>({name,type}));
const rows=[...Array(60)].map((_,i)=>[String(10482-i),`2026-12-${String(16-i%15).padStart(2,'0')}`,`РН-${4820-i}`,cust[i%5],(1250.5+i*873.25%48000).toFixed(2),i%3?null:'5.00',i%4!==0,i%4?`2026-12-16 1${i%9}:24:08`:null]);
const result={columns:cols,rows,more:true,affected:-1,elapsedMs:38,stats:st,analysis:{execMs:21,fetchMs:17,stats:st,tables:[{name:'INVOICE',system:false,seqReads:0,idxReads:1204,inserts:0,updates:0,deletes:0,backouts:0,purges:0,expunges:0},{name:'CUSTOMER',system:false,seqReads:5,idxReads:0,inserts:0,updates:0,deletes:0,backouts:0,purges:0,expunges:0}]},verb:'SELECT',tx:tx(true,window.__dirty),committedDdl:false};
const sql=`-- Неоплаченные и свежие накладные за декабрь
select i.id,
       i.doc_date,
       i.doc_num,
       c.name as customer,
       i.amount,
       i.discount,
       i.is_paid,
       i.paid_at
  from invoice i
  join customer c on c.id = i.customer_id
 where i.doc_date >= date '2026-12-01'
   and i.amount > 1000
 order by i.doc_date desc;
`;
const at=(id,o)=>({id,state:0,system:false,own:false,user:'APP',role:'',address:'10.0.0.1',host:'host',osUser:'app',process:'app.exe',pid:100+id,serverPid:1,protocol:'TCPv4',client:'5.0',charset:'UTF8',since:'2026-12-17T09:00:00',age:3600,stats:st,...o});
const api={
 Version:()=>'0.6.0',Settings:()=>({theme:window.__theme||'dark',codeFont:{family:'',size:14,ligatures:false},gridFont:{family:'',size:12},panels:{}}),
 Profiles:()=>window.__empty?[]:profiles,Connections:()=>[],
 Connect:(id)=>{const p=profiles.find(x=>x.id===id);return{id:'c'+id,profileId:id,name:p.name,env:p.env,readOnly:p.readOnly,server:{version:'5.0.4',ods:'13.1',charset:'UTF8'},txMode:'READ COMMITTED, NO WAIT'}},
 Drafts:()=>[{id:'x',title:'Накладные',tabs:[{title:'Запрос 1',text:sql},{title:'Остатки',text:'select * from stock;'}],active:0}],
 Explorer:()=>({groups}),RefreshMetadata:()=>({groups}),RelationDetails:()=>details,
 Execute:()=>({result}),Fetch:()=>({rows:[],more:false}),History:()=>[],
 OpenTable:()=>structuredClone(table),
 TableEditorInfo:()=>({major:5,charset:'UTF8',readOnly:false,types:['BIGINT','INTEGER','SMALLINT','NUMERIC','VARCHAR','DATE','TIMESTAMP','BOOLEAN','BLOB'].map(n=>({name:n,length:n==='VARCHAR',precision:n==='NUMERIC',text:n==='VARCHAR',since:3})),domains:['D_AMOUNT','D_CODE','D_DATE'],charsets:[{name:'UTF8',collations:['UTF8','UNICODE']}],tables:T}),
 OpenRoutine:()=>({kind:'procedure',name:'P_RESERVE',parts:[{title:'Процедура',sql:'create or alter procedure P_RESERVE (GOODS_ID bigint, QTY numeric(15,3))\nas\n  declare variable REST numeric(15,3);\nbegin\n  select s.qty from stock s\n   where s.goods_id = :goods_id\n    into :rest;\n\n  if (rest < qty) then\n    exception e_no_stock;\nend'}],stamp:'1',readOnly:false}),
 Monitor:()=>({taken:'2026-12-17T10:00:00',database:{pageSize:16384,pages:482113,pageBuffers:8192,oldestTransaction:918200,oldestActive:918233,oldestSnapshot:918233,nextTransaction:921004,sweepInterval:20000,forcedWrites:true,readOnly:false,backupState:0,created:'2021-03-01T10:00:00',stats:st},attachments:[at(1,{own:true,user:'SYSDBA',state:1}),at(2),at(3),at(4,{state:1})],transactions:[],statements:[]}),
 Complete:()=>({from:0,items:[],loading:false}),Hover:()=>'',Definition:()=>null,LogClient:(...a)=>console.log('LOG',...a),
 PlanRun:(id,text)=>({sql,start:0,end:sql.length,params:[],error:''}),SaveDrafts:()=>null,
 Plan:()=>({plan:'',tx:tx()}),
};
window.go={api:{App:new Proxy({},{get:(_,k)=>async(...a)=>k in api?api[k](...a):(console.log('UNMOCKED',k),null)})}};
window.runtime=new Proxy({},{get:()=>()=>()=>{}});
})();
