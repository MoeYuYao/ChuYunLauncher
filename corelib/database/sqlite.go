package database

type SqliteDataProvider struct {}

type SqliteTable struct{}

type SqliteKey struct {
	name interface{}
}

type SqliteValue struct{
	value []interface{}
}

func NewSqliteDataProvider(connectionStr string) (provider SqliteDataProvider, err error){
	
}

func (provider *SqliteDataProvider) GetTable(tableName string){}

func (provider *SqliteDataProvider) CreateTable(tableName string, tableTypes []string){

}

func (provider *SqliteDataProvider) SearchOnDatabase(key SqliteKey){

}

func (table *SqliteTable) SearchOnTable(key SqliteKey){

}

func (provider *SqliteDataProvider) DeleteTable(tableName string){}

func (provider *SqliteDataProvider) Commit(){

}

func (tablle *SqliteTable) InsertKeyValue(key SqliteKey, value SqliteValue){

}

func (table *SqliteTable) GetValue(key string) SqliteValue {

}

func (table *SqliteTable) DeleteValue(key string) {

}