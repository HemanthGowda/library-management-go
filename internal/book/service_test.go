package book

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/HemanthGowda/library-management-go/internal/author"
	"github.com/HemanthGowda/library-management-go/internal/domain"
)

func TestUpdateReplacesMutableFields(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", Title: "Old Title", ISBN: "9780134685991", TotalCopies: 2, AvailableCopies: 1}
	service := NewService(repository)

	response, err := service.Update(context.Background(), "book-1", UpdateBookRequest{
		Title:           str("New Title"),
		AuthorName:      str("New Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Updated description"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(5),
		AvailableCopies: integer(4),
	})
	require.NoError(t, err)
	require.Equal(t, "New Title", response.Title)
	require.Equal(t, "New Author", response.AuthorName)
	require.Equal(t, "9780596009205", response.ISBN)
	require.Equal(t, 5, response.TotalCopies)
	require.Equal(t, 4, response.AvailableCopies)
}

func TestUpdateFailsWhenBookMissing(t *testing.T) {
	service := NewService(newFakeBookRepo())
	_, err := service.Update(context.Background(), "missing", sampleRequest())
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindNotFound, domainErr.Kind)
}

func TestUpdateFailsWhenISBNConflicts(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", ISBN: "9780134685991"}
	repository.books["book-2"] = Book{ID: "book-2", ISBN: "9780596009205"}
	service := NewService(repository)

	_, err := service.Update(context.Background(), "book-1", sampleRequest())
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindConflict, domainErr.Kind)
	require.Contains(t, domainErr.Message, "ISBN")
}

func TestUpdateFailsWhenAvailableExceedsTotal(t *testing.T) {
	repository := newFakeBookRepo()
	repository.books["book-1"] = Book{ID: "book-1", ISBN: "9780134685991"}
	service := NewService(repository)

	_, err := service.Update(context.Background(), "book-1", UpdateBookRequest{
		Title:           str("Title"),
		AuthorName:      str("Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Desc"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(2),
		AvailableCopies: integer(3),
	})
	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindBadRequest, domainErr.Kind)
	require.Contains(t, domainErr.Message, "Available copies")
}

func TestAddBookSuccessfully(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["author-1"] = author.AuthorResponse{
		Id:   "author-1",
		Name: "Paulo Coelho",
	}

	service := NewService(repository)

	response, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.NoError(t, err)
	require.Equal(t, "The Alchemist", response.Title)
	require.Equal(t, "Paulo Coelho", response.AuthorName)
	require.Equal(t, "author-1", response.AuthorID)
	require.Equal(t, 10, response.TotalCopies)
}

func TestAddBookFailsWhenAuthorMissing(t *testing.T) {
	repository := newFakeBookRepo()
	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "missing-author",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenISBNExists(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["author-1"] = author.AuthorResponse{
		Id:   "author-1",
		Name: "Paulo Coelho",
	}

	repository.books["book-1"] = Book{
		ID:   "book-1",
		ISBN: "9780062315007",
	}

	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindConflict, domainErr.Kind)
}

func TestAddBookFailsWhenTitleEmpty(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestEmptyISBNRejects(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}
func TestAddBookFailsWhenISBNInvalid(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "12345",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenYearInvalid(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1200,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenAvailableExceedsTotal(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		PublicationYear: 1988,
		TotalCopies:     5,
		AvailableCopies: 8,
	})

	require.Error(t, err)
}

func TestAddBookFailsWhenDescriptionTooLong(t *testing.T) {
	service := NewService(newFakeBookRepo())

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "author-1",
		ISBN:            "9780062315007",
		Description:     strings.Repeat("a", 2001),
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	})

	require.Error(t, err)
}
func TestViewBook(t *testing.T) {
	repository := newFakeBookRepo()
	bookId := "2ef7a608-dc9b-454e-a6d2-bc05020448a2"

	repository.books[bookId] = Book{
		ID:              bookId,
		Title:           "Designing Data-Intensive Applications",
		AuthorID:        "author-1",
		AuthorName:      "Martin Kleppmann",
		ISBN:            "9781492078005",
		Description:     "The big ideas behind reliable, scalable data systems",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	}

	repository.authors["author-1"] = author.AuthorResponse{
		Id:   "author-1",
		Name: "Martin Kleppmann",
	}

	service := NewService(repository)
	response, err := service.ViewBook(context.Background(), bookId)

	require.NoError(t, err)
	require.Equal(t, "Designing Data-Intensive Applications", response.Title)
	require.Equal(t, "Martin Kleppmann", response.AuthorName)
	require.Equal(t, "9781492078005", response.ISBN)
	require.Equal(t, "The big ideas behind reliable, scalable data systems", response.Description)
	require.Equal(t, 1988, response.PublicationYear)
	require.Equal(t, 10, response.TotalCopies)
	require.Equal(t, 10, response.AvailableCopies)
	require.Equal(t, "Martin Kleppmann", response.Author.Name)
}
func TestViewBookNotFound(t *testing.T) {
	repository := newFakeBookRepo()
	service := NewService(repository)

	_, err := service.ViewBook(context.Background(), "Unknown book")

	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindNotFound, domainErr.Kind)
	require.Contains(t, domainErr.Message, "Book not found")
}
func TestBookRemovedSuccessfully(t *testing.T) {
	repository := newFakeBookRepo()
	bookId := "2ef7a608-dc9b-454e-a6d2-bc05020448a2"

	repository.books[bookId] = Book{
		ID:              bookId,
		Title:           "Designing Data-Intensive Applications",
		AuthorID:        "author-1",
		AuthorName:      "Martin Kleppmann",
		ISBN:            "9781492078005",
		Description:     "The big ideas behind reliable, scalable data systems",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 10,
	}

	service := NewService(repository)
	response, err := service.RemoveBook(context.Background(), bookId)

	require.NoError(t, err)
	require.Equal(t, "Designing Data-Intensive Applications", response.Title)
	require.NotContains(t, repository.books, "2ef7a608-dc9b-454e-a6d2-bc05020448a2")
}
func TestRejectsUnknownBooks(t *testing.T) {
	repository := newFakeBookRepo()
	service := NewService(repository)

	_, err := service.RemoveBook(context.Background(), "Unknown Book")

	var domainErr *domain.Error
	require.ErrorAs(t, err, &domainErr)
	require.Equal(t, domain.KindNotFound, domainErr.Kind)
	require.Contains(t, domainErr.Message, "Book not Found")
}
func TestSearchBooks(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["0316a7f9-571a-40d2-b4bd-c2544ca69dcf"] = author.AuthorResponse{
		Id:          "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		Name:        "Paulo Coelho",
		Biography:   "Brazilian novelist",
		Birth:       1947,
		Nationality: "Brazilian",
	}

	repository.authors["95164d34-b70a-4cf9-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4cf9-aa71-6551d044941f",
		Name:        "Mitch Albom",
		Biography:   "American author",
		Birth:       1958,
		Nationality: "American",
	}

	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		ISBN:            "9780061122415",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 8,
	})

	_, err1 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "Tuesdays with Morrie",
		AuthorID:        "95164d34-b70a-4cf9-aa71-6551d044941f",
		ISBN:            "9780767905923",
		Description:     "A story about life",
		PublicationYear: 1997,
		TotalCopies:     5,
		AvailableCopies: 5,
	})

	require.NoError(t, err)
	require.NoError(t, err1)

	books, err2 := service.SearchBooks(context.Background(), "The", "", "", 1, 2)

	require.NoError(t, err2)
	require.Equal(t, 1, len(books.Books))
	require.Equal(t, 1, books.Total)
	require.Equal(t, "The Alchemist", books.Books[0].Title)
	require.Equal(t, "Paulo Coelho", books.Books[0].Author.Name)
}

func TestPageOnePageContainsTwoRecords(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["0316a7f9-571a-40d2-b4bd-c2544ca69dcf"] = author.AuthorResponse{
		Id:          "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		Name:        "Paulo Coelho",
		Biography:   "Brazilian novelist",
		Birth:       1947,
		Nationality: "Brazilian",
	}

	repository.authors["95164d34-b70a-4cf9-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4cf9-aa71-6551d044941f",
		Name:        "Mitch Albom",
		Biography:   "American author",
		Birth:       1958,
		Nationality: "American",
	}

	repository.authors["95164d34-b70a-4cf9-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4cf9-aa71-6551d044941f",
		Name:        "Paulo Coelho",
		Biography:   "Brazilian novelist",
		Birth:       1947,
		Nationality: "Brazilian",
	}

	repository.authors["95164d34-b70a-4987-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4987-aa71-6551d044941f",
		Name:        "Mitch Albom",
		Biography:   "American author",
		Birth:       1958,
		Nationality: "American",
	}

	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		ISBN:            "9780061122415",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 8,
	})

	_, err1 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "Tuesdays with Morrie",
		AuthorID:        "95164d34-b70a-4cf9-aa71-6551d044941f",
		ISBN:            "9780767905923",
		Description:     "A story about life",
		PublicationYear: 1997,
		TotalCopies:     5,
		AvailableCopies: 5,
	})

	_, err2 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Murkami",
		AuthorID:        "95164d34-b70a-4cf9-aa71-6551d044941f",
		ISBN:            "9780061109415",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 8,
	})

	_, err3 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The project hail mary",
		AuthorID:        "95164d34-b70a-4987-aa71-6551d044941f",
		ISBN:            "9780676905923",
		Description:     "A story about life",
		PublicationYear: 1997,
		TotalCopies:     5,
		AvailableCopies: 5,
	})

	require.NoError(t, err)
	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NoError(t, err3)

	books, err4 := service.SearchBooks(context.Background(), "T", "", "", 1, 2)

	require.NoError(t, err4)

	require.Equal(t, 2, len(books.Books))
	require.Equal(t, 4, books.Total)

}

func TestPageTwoPageContainsTwoRecords(t *testing.T) {
	repository := newFakeBookRepo()

	repository.authors["0316a7f9-571a-40d2-b4bd-c2544ca69dcf"] = author.AuthorResponse{
		Id:          "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		Name:        "Paulo Coelho",
		Biography:   "Brazilian novelist",
		Birth:       1947,
		Nationality: "Brazilian",
	}

	repository.authors["95164d34-b70a-4cf9-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4cf9-aa71-6551d044941f",
		Name:        "Mitch Albom",
		Biography:   "American author",
		Birth:       1958,
		Nationality: "American",
	}

	repository.authors["95164d34-b70a-4cf9-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4cf9-aa71-6551d044941f",
		Name:        "Paulo Coelho",
		Biography:   "Brazilian novelist",
		Birth:       1947,
		Nationality: "Brazilian",
	}

	repository.authors["95164d34-b70a-4987-aa71-6551d044941f"] = author.AuthorResponse{
		Id:          "95164d34-b70a-4987-aa71-6551d044941f",
		Name:        "Mitch Albom",
		Biography:   "American author",
		Birth:       1958,
		Nationality: "American",
	}

	service := NewService(repository)

	_, err := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Alchemist",
		AuthorID:        "0316a7f9-571a-40d2-b4bd-c2544ca69dcf",
		ISBN:            "9780061122415",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 8,
	})

	_, err1 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "Tuesdays with Morrie",
		AuthorID:        "95164d34-b70a-4cf9-aa71-6551d044941f",
		ISBN:            "9780767905923",
		Description:     "A story about life",
		PublicationYear: 1997,
		TotalCopies:     5,
		AvailableCopies: 5,
	})

	_, err2 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The Murkami",
		AuthorID:        "95164d34-b70a-4cf9-aa71-6551d044941f",
		ISBN:            "9780061109415",
		Description:     "A story about following dreams",
		PublicationYear: 1988,
		TotalCopies:     10,
		AvailableCopies: 8,
	})

	_, err3 := service.AddBook(context.Background(), CreateBookRequest{
		Title:           "The project hail mary",
		AuthorID:        "95164d34-b70a-4987-aa71-6551d044941f",
		ISBN:            "9780676905923",
		Description:     "A story about life",
		PublicationYear: 1997,
		TotalCopies:     5,
		AvailableCopies: 5,
	})

	require.NoError(t, err)
	require.NoError(t, err1)
	require.NoError(t, err2)
	require.NoError(t, err3)

	books, err4 := service.SearchBooks(context.Background(), "T", "", "", 1, 2)

	require.NoError(t, err4)

	require.Equal(t, 2, len(books.Books))
	require.Equal(t, 4, books.Total)

}

func sampleRequest() UpdateBookRequest {
	return UpdateBookRequest{
		Title:           str("Title"),
		AuthorName:      str("Author"),
		AuthorID:        str("author-1"),
		ISBN:            str("9780596009205"),
		Description:     str("Desc"),
		PublicationYear: integer(2020),
		TotalCopies:     integer(5),
		AvailableCopies: integer(4),
	}
}

func str(value string) *string { return &value }
func integer(value int) *int   { return &value }

type fakeBookRepo struct {
	books   map[string]Book
	authors map[string]author.AuthorResponse
}

func newFakeBookRepo() *fakeBookRepo {
	return &fakeBookRepo{
		books:   map[string]Book{},
		authors: map[string]author.AuthorResponse{},
	}

}

func (f *fakeBookRepo) FindByID(_ context.Context, id string) (Book, error) {
	book, ok := f.books[id]
	if !ok {
		return Book{}, ErrNotFound
	}
	return book, nil
}

func (f *fakeBookRepo) ISBNUsedByOther(_ context.Context, isbn, id string) (bool, error) {
	for _, book := range f.books {
		if book.ISBN == isbn && book.ID != id {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeBookRepo) Update(_ context.Context, book Book) (Book, error) {
	if _, ok := f.books[book.ID]; !ok {
		return Book{}, ErrNotFound
	}
	f.books[book.ID] = book
	return book, nil
}

func (f *fakeBookRepo) ExistsByISBN(_ context.Context, isbn string) (bool, error) {
	for _, book := range f.books {
		if book.ISBN == isbn {
			return true, nil
		}
	}
	return false, nil
}

func (f *fakeBookRepo) Insert(_ context.Context, book Book) (Book, error) {
	if book.ID == "" {
		book.ID = book.Title
	}

	f.books[book.ID] = book
	return book, nil
}

func (f *fakeBookRepo) AssignAuthor(_ context.Context, bookID, authorID string) error {
	book, ok := f.books[bookID]
	if !ok {
		return ErrNotFound
	}

	a, ok := f.authors[authorID]
	if !ok {
		return ErrAuthorNotFound
	}

	book.AuthorID = authorID
	book.AuthorName = a.Name
	f.books[bookID] = book

	return nil
}

func (f *fakeBookRepo) GetAuthor(_ context.Context, bookID string) (author.AuthorResponse, error) {
	book, ok := f.books[bookID]
	if !ok {
		return author.AuthorResponse{}, ErrNotFound
	}

	a, ok := f.authors[book.AuthorID]
	if !ok {
		return author.AuthorResponse{}, ErrAuthorNotFound
	}

	return a, nil
}
func (f *fakeBookRepo) FindBooksByAuthorID(_ context.Context, authorID string) (AuthorBooksResponse, error) {
	a, ok := f.authors[authorID]
	if !ok {
		return AuthorBooksResponse{}, ErrAuthorNotFound
	}

	response := AuthorBooksResponse{
		AuthorID:   a.Id,
		AuthorName: a.Name,
		Books:      []Book{},
	}

	for _, book := range f.books {
		if book.AuthorID == authorID {
			response.Books = append(response.Books, book)
		}
	}

	return response, nil
}

func (f *fakeBookRepo) ViewBook(_ context.Context, id string) (Book, error) {
	for _, book := range f.books {
		if book.ID == id {
			return book, nil
		}
	}
	return Book{}, ErrNotFound
}

func (f *fakeBookRepo) HasLoan(_ context.Context, id string) (bool, error) {
	if id == "2ef7a608-dc9b-454e-a6d2-bc05020448a2" {
		return true, nil
	}
	return false, nil
}

func (f *fakeBookRepo) DeleteBook(_ context.Context, id string) (Book, error) {
	for title, book := range f.books {
		if book.ID == id {
			delete(f.books, title)
			return book, nil
		}
	}
	return Book{}, ErrNotFound
}
func (f *fakeBookRepo) SearchBooks(_ context.Context, title, authorName, isbn string, limit, offset int) ([]BookResponse, error) {
	books := make([]BookResponse, 0)

	for _, book := range f.books {
		if strings.HasPrefix(strings.ToLower(book.Title), strings.ToLower(title)) {
			authorDetails := f.authors[book.AuthorID]

			books = append(books, BookResponse{
				ID:              book.ID,
				Title:           book.Title,
				AuthorID:        book.AuthorID,
				AuthorName:      authorDetails.Name,
				ISBN:            book.ISBN,
				Description:     book.Description,
				PublicationYear: book.PublicationYear,
				TotalCopies:     book.TotalCopies,
				AvailableCopies: book.AvailableCopies,
				Author:          authorDetails,
			})
		}
	}

	if offset >= len(books) {
		return []BookResponse{}, nil
	}

	end := offset + limit

	if end > len(books) {
		end = len(books)
	}

	return books[offset:end], nil
}

func (f *fakeBookRepo) CountBooks(_ context.Context, title, authorName, isbn string) (int, error) {
	var count int

	for _, book := range f.books {
		if strings.HasPrefix(strings.ToLower(book.Title), strings.ToLower(title)) {
			count += 1
		}
	}

	return count, nil
}
